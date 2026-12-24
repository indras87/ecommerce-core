// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: stats.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const adminCounts = `-- name: AdminCounts :one
SELECT (SELECT count(*) FROM orders WHERE status = 'paid')::bigint AS orders_to_ship,
       (SELECT count(*) FROM return_requests WHERE status IN ('requested','shipped_back','received'))::bigint AS pending_returns,
       (SELECT count(*) FROM product_variants WHERE stock <= $1::int)::bigint AS low_stock
`

type AdminCountsRow struct {
	OrdersToShip   int64
	PendingReturns int64
	LowStock       int64
}

// Angka di menu admin: order dibayar yang belum dikirim, retur yang menunggu tindakan
// (approved menunggu pelanggan sehingga tidak dihitung), varian stok menipis.
func (q *Queries) AdminCounts(ctx context.Context, threshold int32) (AdminCountsRow, error) {
	row := q.db.QueryRow(ctx, adminCounts, threshold)
	var i AdminCountsRow
	err := row.Scan(&i.OrdersToShip, &i.PendingReturns, &i.LowStock)
	return i, err
}

const listLowStockTop = `-- name: ListLowStockTop :many
SELECT v.id AS variant_id, v.sku, p.name AS product_name, v.size, v.color, v.stock,
       coalesce(p.images->>v.color, '')::text AS image_url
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
	Size        string
	Color       string
	Stock       int32
	ImageUrl    string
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
			&i.Size,
			&i.Color,
			&i.Stock,
			&i.ImageUrl,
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

const ordersByProvince = `-- name: OrdersByProvince :many
SELECT province, count(*) AS orders
FROM orders
WHERE status IN ('paid','shipped','delivered','refunded') AND created_at >= $1::timestamptz
GROUP BY province ORDER BY orders DESC, province
`

type OrdersByProvinceRow struct {
	Province string
	Orders   int64
}

func (q *Queries) OrdersByProvince(ctx context.Context, since pgtype.Timestamptz) ([]OrdersByProvinceRow, error) {
	rows, err := q.db.Query(ctx, ordersByProvince, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []OrdersByProvinceRow{}
	for rows.Next() {
		var i OrdersByProvinceRow
		if err := rows.Scan(&i.Province, &i.Orders); err != nil {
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

const pendingReturnsTop = `-- name: PendingReturnsTop :many
SELECT r.id, r.order_id, r.status, r.reason, r.requested_at,
       coalesce(i.product_name, '')::text AS product_name, coalesce(i.image_url, '')::text AS image_url
FROM return_requests r
LEFT JOIN LATERAL (
  SELECT oi.product_name, oi.image_url FROM return_request_items ri JOIN order_items oi ON oi.id = ri.order_item_id
  WHERE ri.return_request_id = r.id ORDER BY ri.id LIMIT 1
) i ON true
WHERE r.status IN ('requested','shipped_back','received')
ORDER BY r.requested_at DESC, r.id DESC LIMIT $1
`

type PendingReturnsTopRow struct {
	ID          int64
	OrderID     int64
	Status      string
	Reason      string
	RequestedAt pgtype.Timestamptz
	ProductName string
	ImageUrl    string
}

func (q *Queries) PendingReturnsTop(ctx context.Context, lim int32) ([]PendingReturnsTopRow, error) {
	rows, err := q.db.Query(ctx, pendingReturnsTop, lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PendingReturnsTopRow{}
	for rows.Next() {
		var i PendingReturnsTopRow
		if err := rows.Scan(
			&i.ID,
			&i.OrderID,
			&i.Status,
			&i.Reason,
			&i.RequestedAt,
			&i.ProductName,
			&i.ImageUrl,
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

const recentCustomers = `-- name: RecentCustomers :many
SELECT user_id,
       (array_agg(customer_name ORDER BY created_at DESC))[1]::text AS name,
       (array_agg(customer_email ORDER BY created_at DESC))[1]::text AS email,
       min(created_at)::timestamptz AS first_order_at,
       count(*) AS orders
FROM orders GROUP BY user_id ORDER BY first_order_at DESC, user_id LIMIT $1
`

type RecentCustomersRow struct {
	UserID       string
	Name         string
	Email        string
	FirstOrderAt pgtype.Timestamptz
	Orders       int64
}

func (q *Queries) RecentCustomers(ctx context.Context, lim int32) ([]RecentCustomersRow, error) {
	rows, err := q.db.Query(ctx, recentCustomers, lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RecentCustomersRow{}
	for rows.Next() {
		var i RecentCustomersRow
		if err := rows.Scan(
			&i.UserID,
			&i.Name,
			&i.Email,
			&i.FirstOrderAt,
			&i.Orders,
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

const recentOrders = `-- name: RecentOrders :many
SELECT o.id, o.status, o.total, o.customer_name, o.customer_email, o.created_at,
       coalesce(i.product_name, '')::text AS product_name, coalesce(i.image_url, '')::text AS image_url,
       (SELECT count(*) FROM order_items x WHERE x.order_id = o.id)::bigint AS item_count
FROM orders o
LEFT JOIN LATERAL (SELECT product_name, image_url FROM order_items WHERE order_id = o.id ORDER BY id LIMIT 1) i ON true
ORDER BY o.created_at DESC, o.id DESC LIMIT $1
`

type RecentOrdersRow struct {
	ID            int64
	Status        string
	Total         int64
	CustomerName  string
	CustomerEmail string
	CreatedAt     pgtype.Timestamptz
	ProductName   string
	ImageUrl      string
	ItemCount     int64
}

func (q *Queries) RecentOrders(ctx context.Context, lim int32) ([]RecentOrdersRow, error) {
	rows, err := q.db.Query(ctx, recentOrders, lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RecentOrdersRow{}
	for rows.Next() {
		var i RecentOrdersRow
		if err := rows.Scan(
			&i.ID,
			&i.Status,
			&i.Total,
			&i.CustomerName,
			&i.CustomerEmail,
			&i.CreatedAt,
			&i.ProductName,
			&i.ImageUrl,
			&i.ItemCount,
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

const salesByCategory = `-- name: SalesByCategory :many
SELECT coalesce(c.name, '')::text AS name, sum(i.unit_price * i.quantity)::bigint AS amount
FROM order_items i
JOIN orders o ON o.id = i.order_id
LEFT JOIN product_variants v ON v.id = i.variant_id
LEFT JOIN products p ON p.id = v.product_id
LEFT JOIN categories c ON c.id = p.category_id
WHERE o.status IN ('paid','shipped','delivered','refunded') AND o.created_at >= $1::timestamptz
GROUP BY 1 ORDER BY 2 DESC, 1
`

type SalesByCategoryRow struct {
	Name   string
	Amount int64
}

// Nilai barang sebelum diskon dan ongkir. Varian yang sudah dihapus masuk kategori kosong.
func (q *Queries) SalesByCategory(ctx context.Context, since pgtype.Timestamptz) ([]SalesByCategoryRow, error) {
	rows, err := q.db.Query(ctx, salesByCategory, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SalesByCategoryRow{}
	for rows.Next() {
		var i SalesByCategoryRow
		if err := rows.Scan(&i.Name, &i.Amount); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const salesDaily = `-- name: SalesDaily :many
WITH p AS (SELECT $1::timestamptz AS since)
SELECT to_char(d.day, 'YYYY-MM-DD')::text AS day,
       coalesce(o.revenue, 0)::bigint AS revenue,
       coalesce(o.orders, 0)::bigint AS orders,
       coalesce(c.customers, 0)::bigint AS customers
FROM p
CROSS JOIN LATERAL generate_series(timezone('UTC', p.since) - interval '30 days', timezone('UTC', p.since) + interval '29 days', interval '1 day') AS d(day)
LEFT JOIN (
  SELECT date_trunc('day', timezone('UTC', s.created_at)) AS day, sum(s.total - s.refunded_amount) AS revenue, count(*) AS orders
  FROM orders s
  WHERE s.status IN ('paid','shipped','delivered','refunded') AND s.created_at >= (SELECT since FROM p) - interval '30 days'
  GROUP BY 1
) o ON o.day = d.day
LEFT JOIN (
  SELECT f.day, count(*) AS customers
  FROM (SELECT date_trunc('day', timezone('UTC', min(u.created_at))) AS day FROM orders u GROUP BY u.user_id) f
  GROUP BY f.day
) c ON c.day = d.day
ORDER BY d.day
`

type SalesDailyRow struct {
	Day       string
	Revenue   int64
	Orders    int64
	Customers int64
}

// Enam puluh hari UTC: 30 hari sebelum @since (tengah malam UTC) sebagai pembanding, lalu 30 hari periode berjalan.
// Penjualan dikurangi refund. Pelanggan baru dihitung pada hari order pertamanya, apa pun statusnya.
func (q *Queries) SalesDaily(ctx context.Context, since pgtype.Timestamptz) ([]SalesDailyRow, error) {
	rows, err := q.db.Query(ctx, salesDaily, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SalesDailyRow{}
	for rows.Next() {
		var i SalesDailyRow
		if err := rows.Scan(
			&i.Day,
			&i.Revenue,
			&i.Orders,
			&i.Customers,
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

const topProducts = `-- name: TopProducts :many
SELECT p.id, p.name, c.name AS category, max(i.image_url)::text AS image_url,
       min(i.unit_price)::bigint AS min_price, max(i.unit_price)::bigint AS max_price,
       sum(i.quantity)::bigint AS quantity, sum(i.unit_price * i.quantity)::bigint AS amount
FROM order_items i
JOIN orders o ON o.id = i.order_id
JOIN product_variants v ON v.id = i.variant_id
JOIN products p ON p.id = v.product_id
JOIN categories c ON c.id = p.category_id
WHERE o.status IN ('paid','shipped','delivered','refunded') AND o.created_at >= $1::timestamptz
GROUP BY p.id, c.name ORDER BY amount DESC, p.id LIMIT $2
`

type TopProductsParams struct {
	Since pgtype.Timestamptz
	Lim   int32
}

type TopProductsRow struct {
	ID       int64
	Name     string
	Category string
	ImageUrl string
	MinPrice int64
	MaxPrice int64
	Quantity int64
	Amount   int64
}

func (q *Queries) TopProducts(ctx context.Context, arg TopProductsParams) ([]TopProductsRow, error) {
	rows, err := q.db.Query(ctx, topProducts, arg.Since, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []TopProductsRow{}
	for rows.Next() {
		var i TopProductsRow
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.Category,
			&i.ImageUrl,
			&i.MinPrice,
			&i.MaxPrice,
			&i.Quantity,
			&i.Amount,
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
