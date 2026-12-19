package order

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/inventory"
	"ecommerce-core/backend/internal/voucher"
)

var ErrOrderNotFound = errors.New("order: not found")

// CancelUnpaid membatalkan order yang masih pending_payment: stok dan voucher kembali tepat sekali.
// paymentStatus adalah "failed" atau "expired". Mengembalikan false (tanpa error) jika order sudah
// bukan pending_payment, sehingga aman dipanggil bersamaan oleh webhook, job dan kompensasi checkout.
func (s *Service) CancelUnpaid(ctx context.Context, orderID int64, paymentStatus, reason string) (bool, error) {
	var cancelled bool
	err := db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		o, err := q.GetOrderForUpdate(ctx, orderID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		cancelled, err = cancelInTx(ctx, q, o, paymentStatus, reason)
		return err
	})
	return cancelled, err
}

// cancelInTx membatalkan order yang barisnya sudah dikunci (FOR UPDATE) oleh pemanggil, di dalam
// transaksi pemanggil. Status dicek pada baris terkunci itu. Urutan lock: order → payment → varian (id naik).
func cancelInTx(ctx context.Context, q *gen.Queries, o gen.Order, paymentStatus, reason string) (bool, error) {
	if paymentStatus != "failed" && paymentStatus != "expired" {
		return false, fmt.Errorf("order: status pembayaran pembatalan tidak valid: %q", paymentStatus)
	}
	if Status(o.Status) != PendingPayment {
		return false, nil
	}
	if err := Transition(PendingPayment, Cancelled); err != nil {
		return false, err
	}
	if err := q.SetOrderStatus(ctx, gen.SetOrderStatusParams{ID: o.ID, Status: string(Cancelled)}); err != nil {
		return false, err
	}
	if err := q.SetPaymentStatusByOrder(ctx, gen.SetPaymentStatusByOrderParams{OrderID: o.ID, Status: paymentStatus}); err != nil {
		return false, err
	}

	items, err := q.ListOrderItems(ctx, o.ID)
	if err != nil {
		return false, err
	}
	var changes []inventory.Change
	var restored []map[string]any
	for _, it := range items {
		if !it.VariantID.Valid { // varian sudah dihapus: tidak ada stok untuk dikembalikan
			continue
		}
		orderID := o.ID
		changes = append(changes, inventory.Change{
			VariantID: it.VariantID.Int64, Delta: it.Quantity, Reason: inventory.ReasonOrderReleased, OrderID: &orderID,
		})
		restored = append(restored, map[string]any{"variantId": it.VariantID.Int64, "quantity": it.Quantity})
	}
	if err := inventory.ApplyAll(ctx, q, changes); err != nil {
		return false, err
	}
	if _, err := voucher.Release(ctx, q, o.ID); err != nil {
		return false, err
	}

	if err := AddEvent(ctx, q, o.ID, EventOrderCancelled, map[string]any{"reason": reason, "paymentStatus": paymentStatus}); err != nil {
		return false, err
	}
	if len(restored) > 0 {
		if err := AddEvent(ctx, q, o.ID, EventStockRestocked, map[string]any{"items": restored, "source": "cancel"}); err != nil {
			return false, err
		}
	}
	return true, nil
}
