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
SELECT v.id AS variant_id, v.sku, p.name AS product_name, v.stock
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE v.stock <= @threshold::int
ORDER BY v.stock ASC, v.id ASC
LIMIT @lim;

-- name: CountPendingReturns :one
-- Retur yang menunggu tindakan admin; approved menunggu pelanggan sehingga tidak dihitung.
SELECT count(*) FROM return_requests WHERE status IN ('requested','shipped_back','received');
