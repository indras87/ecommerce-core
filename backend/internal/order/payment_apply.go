package order

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/payment"
)

// Outcome adalah hasil menerapkan notifikasi: Applied mengubah data, Ignored tidak (duplikat, mundur, atau
// pembayaran masuk setelah order dibatalkan).
type Outcome int

const (
	Ignored Outcome = iota
	Applied
)

var (
	ErrPaymentNotFound     = errors.New("order: pembayaran tidak ditemukan")
	ErrAmountMismatch      = errors.New("order: jumlah notifikasi tidak sama dengan jumlah pembayaran")
	ErrInvalidNotification = errors.New("order: status notifikasi pembayaran tidak valid")
)

// ApplyPayment menerapkan notifikasi pembayaran ke order. Idempotent: notifikasi dengan peringkat status sama
// atau lebih rendah diabaikan. Urutan lock: order → payment → varian → voucher (PLAN.md bagian 4).
// Email konfirmasi dikirim setelah commit, tepat sekali (hanya pada outcome Applied).
func (s *Service) ApplyPayment(ctx context.Context, provider string, n payment.Notification) (Outcome, error) {
	if n.Status != payment.StatusPending && n.Status != payment.StatusPaid &&
		n.Status != payment.StatusFailed && n.Status != payment.StatusExpired {
		return Ignored, ErrInvalidNotification
	}
	var (
		out     Outcome
		paidFor *mail.Message
	)
	err := db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		// Baca tanpa lock hanya untuk mengetahui order_id (tidak berubah); status dibaca ulang setelah lock.
		p0, err := q.GetPaymentByReference(ctx, gen.GetPaymentByReferenceParams{Provider: provider, Reference: n.Reference})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPaymentNotFound
		}
		if err != nil {
			return err
		}
		o, err := q.GetOrderForUpdate(ctx, p0.OrderID)
		if err != nil {
			return err
		}
		p, err := q.GetPaymentForUpdate(ctx, p0.ID)
		if err != nil {
			return err
		}
		if n.Amount != p.Amount {
			return ErrAmountMismatch
		}
		cur := p.Status
		// paid setara peringkat dengan failed/expired, jadi kasus ini harus dicek sebelum aturan peringkat.
		afterCancel := n.Status == payment.StatusPaid && Status(o.Status) == Cancelled &&
			(cur == payment.StatusPending || cur == payment.StatusFailed || cur == payment.StatusExpired)
		if !afterCancel && payment.Rank(n.Status) <= payment.Rank(cur) {
			return nil // duplikat atau mundur
		}
		raw := n.Raw
		if !json.Valid(raw) {
			raw = nil
		}
		switch {
		case afterCancel:
			// Uang masuk setelah order dibatalkan: stok sudah kembali, admin harus menangani manual.
			if err := q.UpdatePaymentPaid(ctx, gen.UpdatePaymentPaidParams{ID: p.ID, PaidAt: pgtype.Timestamptz{Time: s.Clock(), Valid: true}, RawPayload: raw}); err != nil {
				return err
			}
			slog.Error("pembayaran masuk setelah order dibatalkan; butuh penanganan manual", "orderId", o.ID, "reference", p.Reference, "amount", p.Amount)
			return AddEvent(ctx, q, o.ID, EventPaymentAfterCancel, map[string]any{"reference": p.Reference, "amount": p.Amount})

		case n.Status == payment.StatusPaid:
			if Status(o.Status) != PendingPayment {
				return nil
			}
			if err := Transition(PendingPayment, Paid); err != nil {
				return err
			}
			if err := q.SetOrderStatus(ctx, gen.SetOrderStatusParams{ID: o.ID, Status: string(Paid)}); err != nil {
				return err
			}
			if err := q.UpdatePaymentPaid(ctx, gen.UpdatePaymentPaidParams{ID: p.ID, PaidAt: pgtype.Timestamptz{Time: s.Clock(), Valid: true}, RawPayload: raw}); err != nil {
				return err
			}
			if err := AddEvent(ctx, q, o.ID, EventPaymentPaid, map[string]any{"reference": p.Reference, "amount": p.Amount}); err != nil {
				return err
			}
			items, err := q.ListOrderItems(ctx, o.ID)
			if err != nil {
				return err
			}
			sum := mail.OrderSummary{OrderID: o.ID, Subtotal: o.Subtotal, Discount: o.ItemDiscount + o.ShippingDiscount, Shipping: o.ShippingCost, Total: o.Total}
			for _, it := range items {
				sum.Items = append(sum.Items, mail.OrderItem{Name: it.ProductName, Size: it.Size, Color: it.Color, Quantity: int(it.Quantity), Price: it.UnitPrice})
			}
			m := mail.OrderPaid(o.CustomerEmail, sum)
			paidFor = &m
			out = Applied
			return nil

		default: // failed atau expired
			cancelled, err := cancelInTx(ctx, q, o, n.Status, "payment_"+n.Status)
			if err != nil || !cancelled {
				return err
			}
			evt := EventPaymentFailed
			if n.Status == payment.StatusExpired {
				evt = EventPaymentExpired
			}
			out = Applied
			return AddEvent(ctx, q, o.ID, evt, map[string]any{"reference": p.Reference})
		}
	})
	if err != nil {
		return Ignored, err
	}
	if paidFor != nil {
		s.sendMail(ctx, *paidFor)
	}
	return out, nil
}

// mailTimeout membatasi pengiriman email yang berjalan sinkron di request webhook.
const mailTimeout = 3 * time.Second

// sendMail mengirim email best-effort setelah commit: kegagalan hanya di-log.
func (s *Service) sendMail(ctx context.Context, m mail.Message) {
	if s.Mailer == nil {
		return
	}
	mctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), mailTimeout)
	defer cancel()
	if err := s.Mailer.Send(mctx, m); err != nil {
		slog.Error("kirim email gagal", "to", m.To, "subject", m.Subject, "error", err)
	}
}
