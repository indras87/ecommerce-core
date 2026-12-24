package returns

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
)

type AdminSummary struct {
	ID            int64     `json:"id"`
	OrderID       int64     `json:"orderId"`
	CustomerEmail string    `json:"customerEmail"`
	Status        string    `json:"status"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"createdAt"`
}

type AdminOrder struct {
	Total            int64 `json:"total"`
	Subtotal         int64 `json:"subtotal"`
	ItemDiscount     int64 `json:"itemDiscount"`
	RefundableAmount int64 `json:"refundableAmount"`
}

// AdminDetail adalah Detail ditambah data pelanggan, ringkasan order dan saran refund.
type AdminDetail struct {
	Detail
	CustomerEmail   string     `json:"customerEmail"`
	Order           AdminOrder `json:"order"`
	SuggestedRefund int64      `json:"suggestedRefund"`
}

// ListAdmin mengembalikan semua retur, terbaru dulu. status kosong = semua; status tidak dikenal harus
// ditolak pemanggil (ValidStatus).
func (s *Service) ListAdmin(ctx context.Context, status string, limit, offset int) ([]AdminSummary, int64, error) {
	q := gen.New(s.Pool)
	rows, err := q.ListReturnsAdmin(ctx, gen.ListReturnsAdminParams{Status: status, Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.CountReturnsAdmin(ctx, status)
	if err != nil {
		return nil, 0, err
	}
	out := make([]AdminSummary, len(rows))
	for i, r := range rows {
		out[i] = AdminSummary{ID: r.ID, OrderID: r.OrderID, CustomerEmail: r.CustomerEmail, Status: r.Status, Reason: r.Reason, CreatedAt: r.RequestedAt.Time.UTC()}
	}
	return out, total, nil
}

// remainingRefundable adalah total − refund succeeded − refund pending.
func remainingRefundable(ctx context.Context, q *gen.Queries, o gen.Order) (int64, error) {
	sums, err := q.SumRefundsByOrder(ctx, o.ID)
	if err != nil {
		return 0, err
	}
	return max(o.Total-sums.Succeeded-sums.Pending, 0), nil
}

// suggestFor menghitung saran refund untuk retur dari item dan harga snapshot order.
func suggestFor(ctx context.Context, q *gen.Queries, rr gen.ReturnRequest, o gen.Order) (remaining, suggested int64, err error) {
	rows, err := q.ListReturnItemsDetail(ctx, rr.ID)
	if err != nil {
		return 0, 0, err
	}
	remaining, err = remainingRefundable(ctx, q, o)
	if err != nil {
		return 0, 0, err
	}
	lines := make([]Line, len(rows))
	for i, r := range rows {
		lines[i] = Line{UnitPrice: r.UnitPrice, Quantity: int(r.Quantity)}
	}
	return remaining, SuggestRefund(o.Subtotal, o.ItemDiscount, lines, remaining), nil
}

// AdminGet mengembalikan detail retur untuk admin. Tidak ada → ErrNotFound.
func (s *Service) AdminGet(ctx context.Context, id int64) (*AdminDetail, error) {
	q := gen.New(s.Pool)
	rr, err := q.GetReturnByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	o, err := q.GetOrderByID(ctx, rr.OrderID)
	if err != nil {
		return nil, err
	}
	d, err := buildDetail(ctx, q, rr)
	if err != nil {
		return nil, err
	}
	remaining, suggested, err := suggestFor(ctx, q, rr, o)
	if err != nil {
		return nil, err
	}
	return &AdminDetail{
		Detail: *d, CustomerEmail: o.CustomerEmail, SuggestedRefund: suggested,
		Order: AdminOrder{Total: o.Total, Subtotal: o.Subtotal, ItemDiscount: o.ItemDiscount, RefundableAmount: remaining},
	}, nil
}

// adminTransition mengunci baris retur, memeriksa CanTransition untuk pelaku admin, menjalankan mark (UPDATE
// bersyarat) dan mencatat event. Pesan email dibuat dari email pelanggan order dan dikirim setelah commit.
func (s *Service) adminTransition(ctx context.Context, id int64, to, event, adminID string,
	mark func(q *gen.Queries) (int64, error), msg func(email string) mail.Message) error {
	var m mail.Message
	err := db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		rr, err := q.GetReturnForUpdate(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !CanTransition(rr.Status, to, Admin) {
			return ErrInvalidState
		}
		n, err := mark(q)
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrInvalidState
		}
		o, err := q.GetOrderByID(ctx, rr.OrderID)
		if err != nil {
			return err
		}
		m = msg(o.CustomerEmail)
		return order.AddEvent(ctx, q, rr.OrderID, event, map[string]any{"returnId": rr.ID, "adminUserId": adminID})
	})
	if err != nil {
		return err
	}
	mail.SendBestEffort(ctx, s.Mailer, m)
	return nil
}

// Approve menyetujui retur requested; catatan opsional (maks 500 karakter).
func (s *Service) Approve(ctx context.Context, id int64, note, adminID string) error {
	note, err := order.CleanText("note", note, 0, 500)
	if err != nil {
		return err
	}
	return s.adminTransition(ctx, id, StatusApproved, order.EventReturnApproved, adminID,
		func(q *gen.Queries) (int64, error) {
			return q.MarkReturnApproved(ctx, gen.MarkReturnApprovedParams{ID: id, Note: note})
		},
		func(email string) mail.Message { return mail.ReturnApproved(email, id, note) })
}

// Reject menolak retur requested; catatan wajib (3–500 karakter).
func (s *Service) Reject(ctx context.Context, id int64, note, adminID string) error {
	note, err := order.CleanText("note", note, 3, 500)
	if err != nil {
		return err
	}
	return s.adminTransition(ctx, id, StatusRejected, order.EventReturnRejected, adminID,
		func(q *gen.Queries) (int64, error) {
			return q.MarkReturnRejected(ctx, gen.MarkReturnRejectedParams{ID: id, Note: note})
		},
		func(email string) mail.Message { return mail.ReturnRejected(email, id, note) })
}
