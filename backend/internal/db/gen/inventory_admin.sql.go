// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: inventory_admin.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const countAdminVariants = `-- name: CountAdminVariants :one
SELECT COUNT(*)
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE ($1::text = '' OR p.name ILIKE '%' || $1::text || '%' OR v.sku ILIKE '%' || $1::text || '%')
`

func (q *Queries) CountAdminVariants(ctx context.Context, search string) (int64, error) {
	row := q.db.QueryRow(ctx, countAdminVariants, search)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const countMovements = `-- name: CountMovements :one
SELECT COUNT(*) FROM inventory_movements m
WHERE ($1::bigint = 0 OR m.variant_id = $1::bigint)
`

func (q *Queries) CountMovements(ctx context.Context, variantID int64) (int64, error) {
	row := q.db.QueryRow(ctx, countMovements, variantID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const listAdminVariants = `-- name: ListAdminVariants :many
SELECT v.id AS variant_id, v.product_id, p.name AS product_name, v.sku, v.size, v.color, v.price, v.stock
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE ($1::text = '' OR p.name ILIKE '%' || $1::text || '%' OR v.sku ILIKE '%' || $1::text || '%')
ORDER BY v.id
LIMIT $3 OFFSET $2
`

type ListAdminVariantsParams struct {
	Search string
	Off    int32
	Lim    int32
}

type ListAdminVariantsRow struct {
	VariantID   int64
	ProductID   int64
	ProductName string
	Sku         string
	Size        string
	Color       string
	Price       int64
	Stock       int32
}

func (q *Queries) ListAdminVariants(ctx context.Context, arg ListAdminVariantsParams) ([]ListAdminVariantsRow, error) {
	rows, err := q.db.Query(ctx, listAdminVariants, arg.Search, arg.Off, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListAdminVariantsRow{}
	for rows.Next() {
		var i ListAdminVariantsRow
		if err := rows.Scan(
			&i.VariantID,
			&i.ProductID,
			&i.ProductName,
			&i.Sku,
			&i.Size,
			&i.Color,
			&i.Price,
			&i.Stock,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listLowStock = `-- name: ListLowStock :many
SELECT v.id AS variant_id, v.product_id, p.name AS product_name, v.sku, v.size, v.color, v.price, v.stock
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE v.stock <= $1::int
ORDER BY v.stock ASC, v.id ASC
`

type ListLowStockRow struct {
	VariantID   int64
	ProductID   int64
	ProductName string
	Sku         string
	Size        string
	Color       string
	Price       int64
	Stock       int32
}

func (q *Queries) ListLowStock(ctx context.Context, threshold int32) ([]ListLowStockRow, error) {
	rows, err := q.db.Query(ctx, listLowStock, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListLowStockRow{}
	for rows.Next() {
		var i ListLowStockRow
		if err := rows.Scan(
			&i.VariantID,
			&i.ProductID,
			&i.ProductName,
			&i.Sku,
			&i.Size,
			&i.Color,
			&i.Price,
			&i.Stock,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listMovements = `-- name: ListMovements :many
SELECT m.id, m.variant_id, v.sku, m.delta, m.reason, m.stock_after, m.order_id, m.return_request_id,
       m.admin_user_id, m.note, m.created_at
FROM inventory_movements m
JOIN product_variants v ON v.id = m.variant_id
WHERE ($1::bigint = 0 OR m.variant_id = $1::bigint)
ORDER BY m.created_at DESC, m.id DESC
LIMIT $3 OFFSET $2
`

type ListMovementsParams struct {
	VariantID int64
	Off       int32
	Lim       int32
}

type ListMovementsRow struct {
	ID              int64
	VariantID       int64
	Sku             string
	Delta           int32
	Reason          string
	StockAfter      int32
	OrderID         pgtype.Int8
	ReturnRequestID pgtype.Int8
	AdminUserID     pgtype.Text
	Note            pgtype.Text
	CreatedAt       pgtype.Timestamptz
}

func (q *Queries) ListMovements(ctx context.Context, arg ListMovementsParams) ([]ListMovementsRow, error) {
	rows, err := q.db.Query(ctx, listMovements, arg.VariantID, arg.Off, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListMovementsRow{}
	for rows.Next() {
		var i ListMovementsRow
		if err := rows.Scan(
			&i.ID,
			&i.VariantID,
			&i.Sku,
			&i.Delta,
			&i.Reason,
			&i.StockAfter,
			&i.OrderID,
			&i.ReturnRequestID,
			&i.AdminUserID,
			&i.Note,
			&i.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
