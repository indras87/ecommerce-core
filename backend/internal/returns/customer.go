package returns

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/order"
)

type Summary struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"orderId"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"createdAt"`
}

type Item struct {
	ID          int64  `json:"id"`
	OrderItemID int64  `json:"orderItemId"`
	Name        string `json:"name"`
	Size        string `json:"size"`
	Color       string `json:"color"`
	Quantity    int32  `json:"quantity"`
}

type Timestamps struct {
	RequestedAt   time.Time  `json:"requestedAt"`
	ApprovedAt    *time.Time `json:"approvedAt"`
	RejectedAt    *time.Time `json:"rejectedAt"`
	ShippedBackAt *time.Time `json:"shippedBackAt"`
	ReceivedAt    *time.Time `json:"receivedAt"`
	RefundedAt    *time.Time `json:"refundedAt"`
	CancelledAt   *time.Time `json:"cancelledAt"`
}

// Detail adalah detail retur untuk pelanggan (PLAN.md bagian 7.2).
type Detail struct {
	ID             int64      `json:"id"`
	OrderID        int64      `json:"orderId"`
	Status         string     `json:"status"`
	Reason         string     `json:"reason"`
	Description    string     `json:"description"`
	PhotoURLs      []string   `json:"photoUrls"`
	AdminNote      *string    `json:"adminNote"`
	Courier        *string    `json:"courier"`
	TrackingNumber *string    `json:"trackingNumber"`
	Items          []Item     `json:"items"`
	Timestamps     Timestamps `json:"timestamps"`
}

func tsPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	u := t.Time.UTC()
	return &u
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func buildDetail(ctx context.Context, q *gen.Queries, rr gen.ReturnRequest) (*Detail, error) {
	rows, err := q.ListReturnItemsDetail(ctx, rr.ID)
	if err != nil {
		return nil, err
	}
	d := &Detail{
		ID: rr.ID, OrderID: rr.OrderID, Status: rr.Status, Reason: rr.Reason, Description: rr.Description,
		PhotoURLs: rr.PhotoUrls, AdminNote: textPtr(rr.AdminNote), Courier: textPtr(rr.ReturnCourier), TrackingNumber: textPtr(rr.ReturnTrackingNumber),
		Items: make([]Item, len(rows)),
		Timestamps: Timestamps{
			RequestedAt: rr.RequestedAt.Time.UTC(), ApprovedAt: tsPtr(rr.ApprovedAt), RejectedAt: tsPtr(rr.RejectedAt),
			ShippedBackAt: tsPtr(rr.ShippedBackAt), ReceivedAt: tsPtr(rr.ReceivedAt), RefundedAt: tsPtr(rr.RefundedAt), CancelledAt: tsPtr(rr.CancelledAt),
		},
	}
	if d.PhotoURLs == nil {
		d.PhotoURLs = []string{}
	}
	for i, r := range rows {
		d.Items[i] = Item{ID: r.ID, OrderItemID: r.OrderItemID, Name: r.ProductName, Size: r.Size, Color: r.Color, Quantity: r.Quantity}
	}
	return d, nil
}

// ListByUser mengembalikan retur milik userID, terbaru dulu.
func (s *Service) ListByUser(ctx context.Context, userID string, limit, offset int) ([]Summary, int64, error) {
	q := gen.New(s.Pool)
	rows, err := q.ListReturnsByUser(ctx, gen.ListReturnsByUserParams{UserID: userID, Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.CountReturnsByUser(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Summary, len(rows))
	for i, r := range rows {
		out[i] = Summary{ID: r.ID, OrderID: r.OrderID, Status: r.Status, Reason: r.Reason, CreatedAt: r.RequestedAt.Time.UTC()}
	}
	return out, total, nil
}

// Get mengembalikan detail retur milik userID; milik orang lain atau tidak ada → ErrNotFound.
func (s *Service) Get(ctx context.Context, userID string, id int64) (*Detail, error) {
	q := gen.New(s.Pool)
	rr, err := q.GetReturnByIDAndUser(ctx, gen.GetReturnByIDAndUserParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return buildDetail(ctx, q, rr)
}

// transition mengunci baris retur milik userID (kepemilikan dicek sebelum status: 404 mendahului 409), memeriksa
// CanTransition untuk pelaku customer, menjalankan mark (UPDATE bersyarat) lalu mencatat event.
func (s *Service) customerTransition(ctx context.Context, userID string, id int64, to, event string,
	mark func(q *gen.Queries) (int64, error)) error {
	return db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		rr, err := q.GetReturnForUpdate(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && rr.UserID != userID) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if !CanTransition(rr.Status, to, Customer) {
			return ErrInvalidState
		}
		n, err := mark(q)
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrInvalidState
		}
		return order.AddEvent(ctx, q, rr.OrderID, event, map[string]any{"returnId": rr.ID})
	})
}

// Cancel membatalkan retur yang masih requested.
func (s *Service) Cancel(ctx context.Context, userID string, id int64) error {
	return s.customerTransition(ctx, userID, id, StatusCancelled, order.EventReturnCancelled,
		func(q *gen.Queries) (int64, error) { return q.MarkReturnCancelled(ctx, id) })
}

var trackingRe = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

// ShipBack mengisi kurir dan resi pengiriman balik pada retur approved.
func (s *Service) ShipBack(ctx context.Context, userID string, id int64, courier, tracking string) error {
	courier, err := order.CleanText("courier", courier, 2, 50)
	if err != nil {
		return err
	}
	tracking, err = order.CleanText("trackingNumber", tracking, 3, 50)
	if err != nil {
		return err
	}
	if !trackingRe.MatchString(tracking) {
		return invalid("trackingNumber", "hanya huruf, angka dan tanda hubung")
	}
	return s.customerTransition(ctx, userID, id, StatusShippedBack, order.EventReturnShippedBack,
		func(q *gen.Queries) (int64, error) {
			return q.MarkReturnShippedBack(ctx, gen.MarkReturnShippedBackParams{ID: id, Courier: pgtype.Text{String: courier, Valid: true}, TrackingNumber: pgtype.Text{String: tracking, Valid: true}})
		})
}
