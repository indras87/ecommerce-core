package order

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/mail"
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
	var invite *mail.Message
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
			if invite, err = s.reviewInvite(ctx, q, o); err != nil {
				return err
			}
			return AddEvent(ctx, q, o.ID, EventOrderDelivered, data)
		}
		return nil // pending/shipped: hanya status shipment yang maju
	})
	if err != nil {
		return Ignored, err
	}
	if invite != nil {
		s.sendMail(ctx, *invite)
	}
	return out, nil
}

// reviewInvite menyusun email ajakan memberi ulasan; nil bila tidak ada barang yang bisa diulas. Order hanya
// sekali menjadi delivered, jadi email ini juga hanya terkirim sekali.
func (s *Service) reviewInvite(ctx context.Context, q *gen.Queries, o gen.Order) (*mail.Message, error) {
	rows, err := q.ListOrderItemReviews(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	items, err := q.ListOrderItems(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	var list []mail.Item
	for i, it := range items {
		if rows[i].ProductID != 0 {
			list = append(list, mailItem(it))
		}
	}
	if len(list) == 0 {
		return nil, nil
	}
	m := mail.ReviewInvite(o.CustomerEmail, firstName(o.CustomerName), o.ID, list, fmt.Sprintf("%s/orders/%d/review", s.StoreURL, o.ID))
	return &m, nil
}

func mailItem(it gen.OrderItem) mail.Item {
	return mail.Item{Name: it.ProductName, Size: strings.ToUpper(it.Size), Image: it.ImageUrl}
}

func firstName(full string) string {
	name, _, _ := strings.Cut(strings.TrimSpace(full), " ")
	return name
}
