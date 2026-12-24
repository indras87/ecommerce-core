-- name: OrdersChart :many
-- Batas bulan memakai UTC (bukan zona waktu sesi) dan dibandingkan sebagai timestamptz agar bisa memakai indeks.
-- Enam bulan terakhir termasuk bulan @now; bulan tanpa order tetap muncul dengan 0.
SELECT to_char(m.month_start, 'YYYY-MM')::text AS month,
       COUNT(o.id)::bigint AS total,
       (COUNT(o.id) FILTER (WHERE o.status IN ('paid','shipped','delivered','refunded')))::bigint AS successful
FROM (
  SELECT g AS month_start
  FROM generate_series(
    date_trunc('month', timezone('UTC', @now::timestamptz)) - interval '5 months',
    date_trunc('month', timezone('UTC', @now::timestamptz)),
    interval '1 month') AS g
) m
LEFT JOIN orders o
  ON o.created_at >= (m.month_start AT TIME ZONE 'UTC')
 AND o.created_at <  ((m.month_start + interval '1 month') AT TIME ZONE 'UTC')
GROUP BY m.month_start
ORDER BY m.month_start;

-- name: ListLowStockTop :many
SELECT v.id AS variant_id, v.sku, p.name AS product_name, v.size, v.color, v.stock,
       coalesce(p.images->>v.color, '')::text AS image_url
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE v.stock <= @threshold::int
ORDER BY v.stock ASC, v.id ASC
LIMIT @lim;

-- name: AdminCounts :one
-- Angka di menu admin: order dibayar yang belum dikirim, retur yang menunggu tindakan
-- (approved menunggu pelanggan sehingga tidak dihitung), varian stok menipis.
SELECT (SELECT count(*) FROM orders WHERE status = 'paid')::bigint AS orders_to_ship,
       (SELECT count(*) FROM return_requests WHERE status IN ('requested','shipped_back','received'))::bigint AS pending_returns,
       (SELECT count(*) FROM product_variants WHERE stock <= @threshold::int)::bigint AS low_stock;

-- name: SalesDaily :many
-- Enam puluh hari UTC: 30 hari sebelum @since (tengah malam UTC) sebagai pembanding, lalu 30 hari periode berjalan.
-- Penjualan dikurangi refund. Pelanggan baru dihitung pada hari order pertamanya, apa pun statusnya.
WITH p AS (SELECT @since::timestamptz AS since)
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
ORDER BY d.day;

-- name: SalesByCategory :many
-- Nilai barang sebelum diskon dan ongkir. Varian yang sudah dihapus masuk kategori kosong.
SELECT coalesce(c.name, '')::text AS name, sum(i.unit_price * i.quantity)::bigint AS amount
FROM order_items i
JOIN orders o ON o.id = i.order_id
LEFT JOIN product_variants v ON v.id = i.variant_id
LEFT JOIN products p ON p.id = v.product_id
LEFT JOIN categories c ON c.id = p.category_id
WHERE o.status IN ('paid','shipped','delivered','refunded') AND o.created_at >= @since::timestamptz
GROUP BY 1 ORDER BY 2 DESC, 1;

-- name: OrdersByProvince :many
SELECT province, count(*) AS orders
FROM orders
WHERE status IN ('paid','shipped','delivered','refunded') AND created_at >= @since::timestamptz
GROUP BY province ORDER BY orders DESC, province;

-- name: TopProducts :many
SELECT p.id, p.name, c.name AS category, max(i.image_url)::text AS image_url,
       min(i.unit_price)::bigint AS min_price, max(i.unit_price)::bigint AS max_price,
       sum(i.quantity)::bigint AS quantity, sum(i.unit_price * i.quantity)::bigint AS amount
FROM order_items i
JOIN orders o ON o.id = i.order_id
JOIN product_variants v ON v.id = i.variant_id
JOIN products p ON p.id = v.product_id
JOIN categories c ON c.id = p.category_id
WHERE o.status IN ('paid','shipped','delivered','refunded') AND o.created_at >= @since::timestamptz
GROUP BY p.id, c.name ORDER BY amount DESC, p.id LIMIT @lim;

-- name: RecentCustomers :many
SELECT user_id,
       (array_agg(customer_name ORDER BY created_at DESC))[1]::text AS name,
       (array_agg(customer_email ORDER BY created_at DESC))[1]::text AS email,
       min(created_at)::timestamptz AS first_order_at,
       count(*) AS orders
FROM orders GROUP BY user_id ORDER BY first_order_at DESC, user_id LIMIT @lim;

-- name: RecentOrders :many
SELECT o.id, o.status, o.total, o.customer_name, o.customer_email, o.created_at,
       coalesce(i.product_name, '')::text AS product_name, coalesce(i.image_url, '')::text AS image_url,
       (SELECT count(*) FROM order_items x WHERE x.order_id = o.id)::bigint AS item_count
FROM orders o
LEFT JOIN LATERAL (SELECT product_name, image_url FROM order_items WHERE order_id = o.id ORDER BY id LIMIT 1) i ON true
ORDER BY o.created_at DESC, o.id DESC LIMIT @lim;

-- name: PendingReturnsTop :many
SELECT r.id, r.order_id, r.status, r.reason, r.requested_at,
       coalesce(i.product_name, '')::text AS product_name, coalesce(i.image_url, '')::text AS image_url
FROM return_requests r
LEFT JOIN LATERAL (
  SELECT oi.product_name, oi.image_url FROM return_request_items ri JOIN order_items oi ON oi.id = ri.order_item_id
  WHERE ri.return_request_id = r.id ORDER BY ri.id LIMIT 1
) i ON true
WHERE r.status IN ('requested','shipped_back','received')
ORDER BY r.requested_at DESC, r.id DESC LIMIT @lim;
