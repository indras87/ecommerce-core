// Package refund membuat dan menyelesaikan refund. Dua transaksi dengan baris pending di antaranya
// (PLAN.md bagian 8.7); provider dipanggil di luar transaksi. Urutan lock: order → return_requests → varian (id naik).
package refund

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/inventory"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
)

var (
	ErrOrderNotFound     = order.ErrOrderNotFound
	ErrInvalidOrderState = order.ErrInvalidOrderState
	ErrExceedsRemaining  = errors.New("refund: jumlah melebihi sisa yang bisa direfund")
	ErrRestockExceeds    = errors.New("refund: restock melebihi jumlah yang bisa dikembalikan")
	ErrRestockWithReturn = errors.New("refund: refund dari retur tidak boleh memuat restock")
	// ErrReturnNotReceived: retur tidak ada, bukan milik order, atau belum berstatus received.
	ErrReturnNotReceived  = errors.New("refund: retur belum diterima")
	ErrReturnRefundExists = errors.New("refund: retur ini sudah punya refund")
	ErrRefundNotFound     = errors.New("refund: tidak ditemukan")
	ErrInvalidStatus      = errors.New("refund: status notifikasi tidak valid")
)

// providerTimeout membatasi panggilan provider; setelah itu hasil dianggap belum pasti (pending).
const providerTimeout = 30 * time.Second

type RestockItem struct {
	OrderItemID int64
	Quantity    int
}

type CreateInput struct {
	OrderID         int64
	Amount          int64
	Reason          string
	Restock         []RestockItem
	ReturnRequestID *int64
	AdminUserID     string
}

// Refund adalah hasil Create; bentuk JSON mengikuti PLAN.md bagian 7.2.
type Refund struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"orderId"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"createdAt"`
}

type Service struct {
	Pool    *pgxpool.Pool
	Payment payment.Provider
	// Mailer mengirim email setelah commit (best-effort); nil berarti tidak ada email.
	Mailer mail.Mailer
}

func NewService(pool *pgxpool.Pool, prov payment.Provider, mailer mail.Mailer) *Service {
	return &Service{Pool: pool, Payment: prov, Mailer: mailer}
}

func invalid(field, msg string) *order.InputError {
	return &order.InputError{Code: "validation_error", Message: field + ": " + msg}
}

func toRefund(r gen.Refund) Refund {
	return Refund{ID: r.ID, OrderID: r.OrderID, Amount: r.Amount, Status: r.Status, Reason: r.Reason, CreatedAt: r.CreatedAt.Time.UTC()}
}

func validReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if !utf8.ValidString(reason) || strings.ContainsRune(reason, 0) {
		return "", invalid("reason", "mengandung karakter tidak valid")
	}
	if n := utf8.RuneCountInString(reason); n < 3 || n > 500 {
		return "", invalid("reason", "harus 3 sampai 500 karakter")
	}
	return reason, nil
}

// Create membuat refund sebagian atau penuh. Hasilnya bisa pending jika provider belum memberi jawaban final.
func (s *Service) Create(ctx context.Context, in CreateInput) (Refund, error) {
	if in.Amount < 1 {
		return Refund{}, invalid("amount", "harus minimal 1")
	}
	return s.create(ctx, in, false)
}

// CancelAndRefund membuat refund PENUH sisa untuk order paid (belum dikirim) dengan restock semua item sisa.
// Sisa dan jumlah restock dihitung di transaksi yang mengunci order.
func (s *Service) CancelAndRefund(ctx context.Context, orderID int64, reason, adminUserID string) (Refund, error) {
	return s.create(ctx, CreateInput{OrderID: orderID, Reason: reason, AdminUserID: adminUserID}, true)
}

func (s *Service) create(ctx context.Context, in CreateInput, full bool) (Refund, error) {
	reason, err := validReason(in.Reason)
	if err != nil {
		return Refund{}, err
	}
	in.Reason = reason
	if strings.TrimSpace(in.AdminUserID) == "" {
		return Refund{}, invalid("adminUserId", "wajib diisi")
	}
	restock := make(map[int64]int64, len(in.Restock)) // order_item_id → jumlah (digabung bila item muncul dua kali)
	for _, r := range in.Restock {
		if r.OrderItemID < 1 || r.Quantity < 1 {
			return Refund{}, invalid("restockItems", "orderItemId dan quantity harus minimal 1")
		}
		restock[r.OrderItemID] += int64(r.Quantity)
	}
	if in.ReturnRequestID != nil && len(restock) > 0 {
		return Refund{}, ErrRestockWithReturn
	}

	var created gen.Refund
	var payRef, payProviderRef string
	err = db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		o, err := q.GetOrderForUpdate(ctx, in.OrderID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		switch order.Status(o.Status) {
		case order.Paid:
		case order.Shipped, order.Delivered:
			if full {
				return ErrInvalidOrderState
			}
		default:
			return ErrInvalidOrderState
		}
		p, err := q.GetPaymentByOrder(ctx, o.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidOrderState
		}
		if err != nil {
			return err
		}
		if p.Status != payment.StatusPaid && p.Status != payment.StatusPartiallyRefunded {
			return ErrInvalidOrderState
		}
		sums, err := q.SumRefundsByOrder(ctx, o.ID)
		if err != nil {
			return err
		}
		remaining := o.Total - sums.Succeeded - sums.Pending
		items, err := q.ListOrderItems(ctx, o.ID)
		if err != nil {
			return err
		}
		pendingRows, err := q.GetPendingRestockByOrderItem(ctx, o.ID)
		if err != nil {
			return err
		}
		pending := make(map[int64]int64, len(pendingRows))
		for _, r := range pendingRows {
			pending[r.OrderItemID] = r.Quantity
		}
		// available = jumlah yang masih bisa di-restock; item tanpa varian (sudah dihapus) tidak bisa.
		available := make(map[int64]int64, len(items))
		for _, it := range items {
			if it.VariantID.Valid {
				available[it.ID] = int64(it.Quantity) - int64(it.RestockedQty) - pending[it.ID]
			}
		}

		amount := in.Amount
		if full {
			amount = remaining
			for id, n := range available {
				if n > 0 {
					restock[id] = n
				}
			}
		}
		if amount < 1 || amount > remaining {
			return ErrExceedsRemaining
		}
		known := make(map[int64]bool, len(items))
		for _, it := range items {
			known[it.ID] = true
		}
		for id, n := range restock {
			if !known[id] {
				return invalid("restockItems", "item bukan milik order")
			}
			if n > available[id] {
				return ErrRestockExceeds
			}
		}

		var returnID pgtype.Int8
		if in.ReturnRequestID != nil {
			rr, err := q.GetReturnForUpdate(ctx, *in.ReturnRequestID)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && (rr.OrderID != o.ID || rr.Status != "received")) {
				return ErrReturnNotReceived
			}
			if err != nil {
				return err
			}
			n, err := q.CountActiveRefundsByReturn(ctx, pgtype.Int8{Int64: rr.ID, Valid: true})
			if err != nil {
				return err
			}
			if n > 0 {
				return ErrReturnRefundExists
			}
			returnID = pgtype.Int8{Int64: rr.ID, Valid: true}
		}

		created, err = q.InsertRefund(ctx, gen.InsertRefundParams{
			OrderID: o.ID, PaymentID: p.ID, ReturnRequestID: returnID, Amount: amount, Reason: in.Reason, AdminUserID: in.AdminUserID,
		})
		if err != nil {
			return err
		}
		for id, n := range restock {
			if err := q.InsertRefundItem(ctx, gen.InsertRefundItemParams{RefundID: created.ID, OrderItemID: id, Quantity: int32(n)}); err != nil {
				return err
			}
		}
		payRef, payProviderRef = p.Reference, p.ProviderReference.String
		return order.AddEvent(ctx, q, o.ID, order.EventRefundCreated, map[string]any{
			"refundId": created.ID, "amount": amount, "adminUserId": in.AdminUserID,
		})
	})
	if err != nil {
		return Refund{}, err
	}

	// Di luar transaksi dan tidak ikut batal bersama request: refund yang sudah dicatat harus diselesaikan.
	pctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), providerTimeout)
	defer cancel()
	res, perr := s.Payment.Refund(pctx, payment.RefundRequest{
		Reference: payRef, ProviderRef: payProviderRef, RefundKey: fmt.Sprintf("refund-%d", created.ID),
		Amount: created.Amount, Reason: created.Reason,
	})
	status, providerRef := res.Status, res.Reference
	switch {
	case perr != nil && (errors.Is(perr, context.DeadlineExceeded) || errors.Is(perr, context.Canceled)):
		// Hasil tidak pasti: biarkan pending supaya tidak ada refund ganda (D10); notifikasi provider akan menyelesaikannya.
		slog.Error("refund: provider tidak menjawab tepat waktu, refund dibiarkan pending", "refundId", created.ID, "error", perr)
		status, providerRef = payment.RefundPending, ""
	case perr != nil:
		slog.Error("refund: provider menolak refund", "refundId", created.ID, "error", perr)
		status, providerRef = payment.RefundFailed, ""
	case status != payment.RefundSucceeded && status != payment.RefundFailed:
		status = payment.RefundPending
	}
	final, msgs, err := s.finalize(context.WithoutCancel(ctx), created.ID, status, providerRef)
	if err != nil {
		return Refund{}, err
	}
	s.send(ctx, msgs)
	return toRefund(final), nil
}

// Finalize menerapkan hasil refund dari notifikasi async provider. Idempotent: refund yang sudah
// succeeded atau failed tidak berubah. Status pending tidak mengubah apa pun.
func (s *Service) Finalize(ctx context.Context, refundID int64, status string) error {
	switch status {
	case payment.RefundPending, payment.RefundSucceeded, payment.RefundFailed:
	default:
		return fmt.Errorf("%w: %q", ErrInvalidStatus, status)
	}
	_, msgs, err := s.finalize(ctx, refundID, status, "")
	if err != nil {
		return err
	}
	s.send(ctx, msgs)
	return nil
}

// FindByProviderRef mencari refund dari referensi refund provider. Tidak ada → ErrRefundNotFound.
func (s *Service) FindByProviderRef(ctx context.Context, provider, ref string) (int64, error) {
	id, err := gen.New(s.Pool).GetRefundByProviderRef(ctx, gen.GetRefundByProviderRefParams{Provider: provider, ProviderReference: pgtype.Text{String: ref, Valid: ref != ""}})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrRefundNotFound
	}
	return id, err
}

func (s *Service) send(ctx context.Context, msgs []mail.Message) {
	for _, m := range msgs {
		mail.SendBestEffort(ctx, s.Mailer, m)
	}
}

// finalize adalah transaksi 2: kunci order lalu refund, terapkan hasil bila refund masih pending.
func (s *Service) finalize(ctx context.Context, refundID int64, status, providerRef string) (gen.Refund, []mail.Message, error) {
	var (
		out  gen.Refund
		msgs []mail.Message
	)
	err := db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		r0, err := q.GetRefund(ctx, refundID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRefundNotFound
		}
		if err != nil {
			return err
		}
		// order_id tidak berubah, jadi dibaca tanpa lock; status refund dibaca ulang setelah order terkunci.
		o, err := q.GetOrderForUpdate(ctx, r0.OrderID)
		if err != nil {
			return err
		}
		r, err := q.GetRefundForUpdate(ctx, refundID)
		if err != nil {
			return err
		}
		out = r
		if r.Status != payment.RefundPending {
			return nil
		}
		if status == payment.RefundPending && providerRef == "" {
			return nil
		}
		if out, err = q.SetRefundResult(ctx, gen.SetRefundResultParams{ID: r.ID, Status: status, ProviderReference: providerRef}); err != nil {
			return err
		}
		switch status {
		case payment.RefundFailed:
			return order.AddEvent(ctx, q, o.ID, order.EventRefundFailed, map[string]any{"refundId": r.ID, "amount": r.Amount})
		case payment.RefundSucceeded:
			msgs, err = applySucceeded(ctx, q, o, r)
			return err
		}
		return nil
	})
	return out, msgs, err
}

// applySucceeded dipanggil dengan order dan refund sudah terkunci dan refund masih pending.
func applySucceeded(ctx context.Context, q *gen.Queries, o gen.Order, r gen.Refund) ([]mail.Message, error) {
	refunded := o.RefundedAmount + r.Amount
	if refunded > o.Total {
		return nil, fmt.Errorf("refund %d: total refund %d melebihi total order %d", r.ID, refunded, o.Total)
	}
	if err := q.AddOrderRefundedAmount(ctx, gen.AddOrderRefundedAmountParams{ID: o.ID, Amount: r.Amount}); err != nil {
		return nil, err
	}
	payStatus := payment.StatusPartiallyRefunded
	if refunded == o.Total {
		payStatus = payment.StatusRefunded
		if err := order.Transition(order.Status(o.Status), order.Refunded); err != nil {
			return nil, err
		}
		if err := q.SetOrderStatus(ctx, gen.SetOrderStatusParams{ID: o.ID, Status: string(order.Refunded)}); err != nil {
			return nil, err
		}
	}
	if err := q.SetPaymentRefundStatus(ctx, gen.SetPaymentRefundStatusParams{OrderID: o.ID, Status: payStatus}); err != nil {
		return nil, err
	}

	if r.ReturnRequestID.Valid { // lock retur sebelum varian
		if _, err := q.GetReturnForUpdate(ctx, r.ReturnRequestID.Int64); err != nil {
			return nil, err
		}
	}
	rows, err := q.ListRefundItemsForRestock(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	var changes []inventory.Change
	var restored []map[string]any
	for _, it := range rows {
		if err := q.AddRestockedQty(ctx, gen.AddRestockedQtyParams{ID: it.OrderItemID, Quantity: it.Quantity}); err != nil {
			return nil, err
		}
		if !it.VariantID.Valid {
			continue
		}
		orderID := o.ID
		changes = append(changes, inventory.Change{VariantID: it.VariantID.Int64, Delta: it.Quantity, Reason: inventory.ReasonRefundRestock, OrderID: &orderID})
		restored = append(restored, map[string]any{"variantId": it.VariantID.Int64, "quantity": it.Quantity})
	}
	if err := inventory.ApplyAll(ctx, q, changes); err != nil {
		return nil, err
	}

	if err := order.AddEvent(ctx, q, o.ID, order.EventRefundSucceeded, map[string]any{"refundId": r.ID, "amount": r.Amount}); err != nil {
		return nil, err
	}
	if len(restored) > 0 {
		if err := order.AddEvent(ctx, q, o.ID, order.EventStockRestocked, map[string]any{"items": restored, "source": "refund"}); err != nil {
			return nil, err
		}
	}
	msgs := []mail.Message{mail.RefundSucceeded(o.CustomerEmail, o.ID, r.Amount, r.Reason)}
	if r.ReturnRequestID.Valid {
		n, err := q.MarkReturnRefunded(ctx, r.ReturnRequestID.Int64)
		if err != nil {
			return nil, err
		}
		if n == 1 {
			if err := order.AddEvent(ctx, q, o.ID, order.EventReturnRefunded, map[string]any{"returnId": r.ReturnRequestID.Int64, "refundId": r.ID}); err != nil {
				return nil, err
			}
			msgs = append(msgs, mail.ReturnRefunded(o.CustomerEmail, r.ReturnRequestID.Int64, r.Amount))
		}
	}
	return msgs, nil
}
