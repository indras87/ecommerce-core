// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: stats.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const countPendingReturns = `-- name: CountPendingReturns :one
SELECT count(*) FROM return_requests WHERE status IN ('requested','shipped_back','received')
`

// Retur yang menunggu tindakan admin; approved menunggu pelanggan sehingga tidak dihitung.
func (q *Queries) CountPendingReturns(ctx context.Context) (int64, error) {
	row := q.db.QueryRow(ctx, countPendingReturns)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const listLowStockTop = `-- name: ListLowStockTop :many
SELECT v.id AS variant_id, v.sku, p.name AS product_name, v.stock
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE v.stock <= $1::int
ORDER BY v.stock ASC, v.id ASC
LIMIT $2
`

type ListLowStockTopParams struct {
	Threshold int32
	Lim       int32
}

type ListLowStockTopRow struct {
	VariantID   int64
	Sku         string
	ProductName string
	Stock       int32
}

func (q *Queries) ListLowStockTop(ctx context.Context, arg ListLowStockTopParams) ([]ListLowStockTopRow, error) {
	rows, err := q.db.Query(ctx, listLowStockTop, arg.Threshold, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListLowStockTopRow{}
	for rows.Next() {
		var i ListLowStockTopRow
		if err := rows.Scan(
			&i.VariantID,
			&i.Sku,
			&i.ProductName,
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

const ordersChart = `-- name: OrdersChart :many
SELECT to_char(m.month_start, 'YYYY-MM')::text AS month,
       COUNT(o.id)::bigint AS total,
       (COUNT(o.id) FILTER (WHERE o.status IN ('paid','shipped','delivered','refunded')))::bigint AS successful
FROM (
  SELECT g AS month_start
  FROM generate_series(
    date_trunc('month', timezone('UTC', $1::timestamptz)) - interval '5 months',
    date_trunc('month', timezone('UTC', $1::timestamptz)),
    interval '1 month') AS g
) m
LEFT JOIN orders o
  ON o.created_at >= (m.month_start AT TIME ZONE 'UTC')
 AND o.created_at <  ((m.month_start + interval '1 month') AT TIME ZONE 'UTC')
GROUP BY m.month_start
ORDER BY m.month_start
`

type OrdersChartRow struct {
	Month      string
	Total      int64
	Successful int64
}

// Batas bulan memakai UTC (bukan zona waktu sesi) dan dibandingkan sebagai timestamptz agar bisa memakai indeks.
// Enam bulan terakhir termasuk bulan @now; bulan tanpa order tetap muncul dengan 0.
func (q *Queries) OrdersChart(ctx context.Context, now pgtype.Timestamptz) ([]OrdersChartRow, error) {
	rows, err := q.db.Query(ctx, ordersChart, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []OrdersChartRow{}
	for rows.Next() {
		var i OrdersChartRow
		if err := rows.Scan(&i.Month, &i.Total, &i.Successful); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
