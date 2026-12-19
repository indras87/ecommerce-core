// Package inventory adalah satu-satunya jalan mengubah stok varian; setiap perubahan tercatat di inventory_movements.
package inventory

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db/gen"
)

const (
	ReasonInitial       = "initial"
	ReasonAdjustment    = "adjustment"
	ReasonOrderReserved = "order_reserved"
	ReasonOrderReleased = "order_released"
	ReasonRefundRestock = "refund_restock"
	ReasonReturnRestock = "return_restock"
)

var (
	ErrInsufficientStock = errors.New("inventory: insufficient stock")
	ErrVariantNotFound   = errors.New("inventory: variant not found")
	ErrZeroDelta         = errors.New("inventory: delta must not be zero")
)

type Change struct {
	VariantID         int64
	Delta             int32
	Reason            string
	OrderID           *int64
	ReturnRequestID   *int64
	AdminUserID, Note string
}

func int8Of(p *int64) pgtype.Int8 {
	if p == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *p, Valid: true}
}

func textOf(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// Apply mengubah stok satu varian secara atomik dan mencatat movement. Pemanggil wajib
// memberi q yang terikat transaksi (db.WithTx) agar stok dan catatan commit bersama.
func Apply(ctx context.Context, q *gen.Queries, c Change) (int32, error) {
	if c.Delta == 0 {
		return 0, ErrZeroDelta
	}
	stock, err := q.ApplyStockDelta(ctx, gen.ApplyStockDeltaParams{Delta: c.Delta, ID: c.VariantID})
	if errors.Is(err, pgx.ErrNoRows) {
		exists, err := q.VariantExists(ctx, c.VariantID)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, ErrVariantNotFound
		}
		return 0, ErrInsufficientStock
	}
	if err != nil {
		return 0, err
	}
	err = q.InsertMovement(ctx, gen.InsertMovementParams{
		VariantID:       c.VariantID,
		Delta:           c.Delta,
		Reason:          c.Reason,
		OrderID:         int8Of(c.OrderID),
		ReturnRequestID: int8Of(c.ReturnRequestID),
		AdminUserID:     textOf(c.AdminUserID),
		Note:            textOf(c.Note),
		StockAfter:      stock,
	})
	if err != nil {
		return 0, fmt.Errorf("catat movement: %w", err)
	}
	return stock, nil
}

// ApplyAll menerapkan semua perubahan berurutan menurut VariantID naik (aturan urutan lock,
// PLAN.md bagian 8) dan berhenti di error pertama. Harus dipanggil di dalam db.WithTx.
func ApplyAll(ctx context.Context, q *gen.Queries, changes []Change) error {
	sorted := slices.Clone(changes)
	slices.SortStableFunc(sorted, func(a, b Change) int {
		switch {
		case a.VariantID < b.VariantID:
			return -1
		case a.VariantID > b.VariantID:
			return 1
		}
		return 0
	})
	for _, c := range sorted {
		if _, err := Apply(ctx, q, c); err != nil {
			return err
		}
	}
	return nil
}
