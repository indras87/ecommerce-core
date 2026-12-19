-- name: ListAdminVariants :many
SELECT v.id AS variant_id, v.product_id, p.name AS product_name, v.sku, v.size, v.color, v.price, v.stock
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE (@search::text = '' OR p.name ILIKE '%' || @search::text || '%' OR v.sku ILIKE '%' || @search::text || '%')
ORDER BY v.id
LIMIT @lim OFFSET @off;

-- name: CountAdminVariants :one
SELECT COUNT(*)
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE (@search::text = '' OR p.name ILIKE '%' || @search::text || '%' OR v.sku ILIKE '%' || @search::text || '%');

-- name: ListLowStock :many
SELECT v.id AS variant_id, v.product_id, p.name AS product_name, v.sku, v.size, v.color, v.price, v.stock
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE v.stock <= @threshold::int
ORDER BY v.stock ASC, v.id ASC;

-- name: ListMovements :many
SELECT m.id, m.variant_id, v.sku, m.delta, m.reason, m.stock_after, m.order_id, m.return_request_id,
       m.admin_user_id, m.note, m.created_at
FROM inventory_movements m
JOIN product_variants v ON v.id = m.variant_id
WHERE (@variant_id::bigint = 0 OR m.variant_id = @variant_id::bigint)
ORDER BY m.created_at DESC, m.id DESC
LIMIT @lim OFFSET @off;

-- name: CountMovements :one
SELECT COUNT(*) FROM inventory_movements m
WHERE (@variant_id::bigint = 0 OR m.variant_id = @variant_id::bigint);
