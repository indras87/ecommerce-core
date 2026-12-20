package order

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/shipping"
)

var (
	ErrShipmentNotFound            = errors.New("order: pengiriman tidak ditemukan")
	ErrInvalidShippingNotification = errors.New("order: status notifikasi pengiriman tidak valid")
)

// ApplyShipping menerapkan notifikasi pengiriman. Idempotent: status dengan peringkat sama atau lebih
// rendah diabaikan, begitu juga notifikasi untuk order yang tidak lagi shipped (mis. sudah refunded) dan
// failed setelah delivered. Urutan lock: order → shipment (PLAN.md bagian 4).
func (s *Service) ApplyShipping(ctx context.Context, provider string, n shipping.Notification) (Outcome, error) {
	if shipping.Rank(n.Status) < 0 {
		return Ignored, ErrInvalidShippingNotification
	}
	out := Ignored
	err := db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		// Baca tanpa lock hanya untuk mengetahui id; status dibaca ulang setelah lock.
		sh0, err := q.GetShipmentByTracking(ctx, gen.GetShipmentByTrackingParams{Provider: provider, TrackingNumber: n.TrackingNumber})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrShipmentNotFound
		}
		if err != nil {
			return err
		}
		o, err := q.GetOrderForUpdate(ctx, sh0.OrderID)
		if err != nil {
			return err
		}
		sh, err := q.GetShipmentForUpdate(ctx, sh0.ID)
		if err != nil {
			return err
		}
		cur := shipping.Status(sh.Status)
		if Status(o.Status) != Shipped || cur == shipping.StatusDelivered || shipping.Rank(n.Status) <= shipping.Rank(cur) {
			return nil
		}
		if err := q.UpdateShipmentStatus(ctx, gen.UpdateShipmentStatusParams{ID: sh.ID, Status: string(n.Status)}); err != nil {
			return err
		}
		out = Applied
		data := map[string]any{"trackingNumber": sh.TrackingNumber}
		switch n.Status {
		case shipping.StatusInTransit:
			return AddEvent(ctx, q, o.ID, EventShipmentInTransit, data)
		case shipping.StatusFailed:
			return AddEvent(ctx, q, o.ID, EventShipmentFailed, data)
		case shipping.StatusDelivered:
			if err := Transition(Shipped, Delivered); err != nil {
				return err
			}
			if err := q.SetOrderDelivered(ctx, gen.SetOrderDeliveredParams{ID: o.ID, DeliveredAt: pgtype.Timestamptz{Time: s.Clock(), Valid: true}}); err != nil {
				return err
			}
			return AddEvent(ctx, q, o.ID, EventOrderDelivered, data)
		}
		return nil // pending/shipped: hanya status shipment yang maju
	})
	if err != nil {
		return Ignored, err
	}
	return out, nil
}
