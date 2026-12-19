// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: inventory.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const applyStockDelta = `-- name: ApplyStockDelta :one
UPDATE product_variants SET stock = stock + $1::int, updated_at = now()
WHERE id = $2 AND stock + $1::int >= 0
RETURNING stock
`

type ApplyStockDeltaParams struct {
	Delta int32
	ID    int64
}

func (q *Queries) ApplyStockDelta(ctx context.Context, arg ApplyStockDeltaParams) (int32, error) {
	row := q.db.QueryRow(ctx, applyStockDelta, arg.Delta, arg.ID)
	var stock int32
	err := row.Scan(&stock)
	return stock, err
}

const insertMovement = `-- name: InsertMovement :exec
INSERT INTO inventory_movements (variant_id, delta, reason, order_id, return_request_id, admin_user_id, note, stock_after)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
`

type InsertMovementParams struct {
	VariantID       int64
	Delta           int32
	Reason          string
	OrderID         pgtype.Int8
	ReturnRequestID pgtype.Int8
	AdminUserID     pgtype.Text
	Note            pgtype.Text
	StockAfter      int32
}

func (q *Queries) InsertMovement(ctx context.Context, arg InsertMovementParams) error {
	_, err := q.db.Exec(ctx, insertMovement,
		arg.VariantID,
		arg.Delta,
		arg.Reason,
		arg.OrderID,
		arg.ReturnRequestID,
		arg.AdminUserID,
		arg.Note,
		arg.StockAfter,
	)
	return err
}

const variantExists = `-- name: VariantExists :one
SELECT EXISTS (SELECT 1 FROM product_variants WHERE id = $1)
`

func (q *Queries) VariantExists(ctx context.Context, id int64) (bool, error) {
	row := q.db.QueryRow(ctx, variantExists, id)
	var exists bool
	err := row.Scan(&exists)
	return exists, err
}
