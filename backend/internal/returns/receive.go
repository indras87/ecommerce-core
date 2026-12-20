package returns

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/inventory"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
)

// Decision adalah keputusan restock untuk satu item retur.
type Decision struct {
	ReturnItemID int64
	Restock      bool
}

// Receive menandai barang retur diterima (shipped_back → received) dan me-restock item yang dipilih tepat sekali.
// Urutan lock: order → retur → varian (id naik). decisions harus mencakup semua item retur tepat satu kali.
func (s *Service) Receive(ctx context.Context, id int64, decisions []Decision, adminID string) error {
	var m mail.Message
	err := db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		// order_id tidak berubah, jadi retur dibaca tanpa lock untuk mengetahui order; status dibaca ulang setelah lock.
		rr0, err := q.GetReturnByID(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		o, err := q.GetOrderForUpdate(ctx, rr0.OrderID)
		if err != nil {
			return err
		}
		rr, err := q.GetReturnForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if !CanTransition(rr.Status, StatusReceived, Admin) {
			return ErrInvalidState
		}
		rows, err := q.ListReturnItemsDetail(ctx, id)
		if err != nil {
			return err
		}
		restock := make(map[int64]bool, len(decisions))
		for _, d := range decisions {
			if _, dup := restock[d.ReturnItemID]; dup {
				return ErrDecisionsIncomplete
			}
			restock[d.ReturnItemID] = d.Restock
		}
		if len(restock) != len(rows) {
			return ErrDecisionsIncomplete
		}
		for _, r := range rows {
			if _, ok := restock[r.ID]; !ok {
				return ErrDecisionsIncomplete
			}
		}

		// Sisa yang boleh di-restock = dibeli − sudah di-restock − restock refund yang masih pending.
		items, err := q.ListOrderItems(ctx, o.ID)
		if err != nil {
			return err
		}
		pendingRows, err := q.GetPendingRestockByOrderItem(ctx, o.ID)
		if err != nil {
			return err
		}
		avail := make(map[int64]int64, len(items))
		for _, it := range items {
			avail[it.ID] = int64(it.Quantity) - int64(it.RestockedQty)
		}
		for _, p := range pendingRows {
			avail[p.OrderItemID] -= p.Quantity
		}

		var changes []inventory.Change
		var restored []map[string]any
		for _, r := range rows {
			if err := q.SetReturnItemRestock(ctx, gen.SetReturnItemRestockParams{ID: r.ID, Restock: restock[r.ID]}); err != nil {
				return err
			}
			if !restock[r.ID] {
				continue
			}
			if !r.VariantID.Valid || int64(r.Quantity) > avail[r.OrderItemID] {
				return ErrRestockExceeds
			}
			avail[r.OrderItemID] -= int64(r.Quantity)
			if err := q.AddRestockedQty(ctx, gen.AddRestockedQtyParams{ID: r.OrderItemID, Quantity: r.Quantity}); err != nil {
				return err
			}
			orderID, returnID := o.ID, rr.ID
			changes = append(changes, inventory.Change{
				VariantID: r.VariantID.Int64, Delta: r.Quantity, Reason: inventory.ReasonReturnRestock, OrderID: &orderID, ReturnRequestID: &returnID,
			})
			restored = append(restored, map[string]any{"variantId": r.VariantID.Int64, "quantity": r.Quantity})
		}
		if err := inventory.ApplyAll(ctx, q, changes); err != nil {
			return err
		}
		n, err := q.MarkReturnReceived(ctx, id)
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrInvalidState
		}
		if err := order.AddEvent(ctx, q, o.ID, order.EventReturnReceived, map[string]any{"returnId": id, "adminUserId": adminID}); err != nil {
			return err
		}
		if len(restored) > 0 {
			if err := order.AddEvent(ctx, q, o.ID, order.EventStockRestocked, map[string]any{"items": restored, "source": "return", "returnId": id}); err != nil {
				return err
			}
		}
		m = mail.ReturnReceived(o.CustomerEmail, id)
		return nil
	})
	if err != nil {
		return err
	}
	mail.SendBestEffort(ctx, s.Mailer, m)
	return nil
}
