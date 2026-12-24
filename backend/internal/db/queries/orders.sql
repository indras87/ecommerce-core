-- name: InsertOrderEvent :exec
INSERT INTO order_events (order_id, event_type, data) VALUES (@order_id, @event_type, @data);

-- name: GetOrderForUpdate :one
SELECT * FROM orders WHERE id = @id FOR UPDATE;

-- name: ListOrderItems :many
SELECT * FROM order_items WHERE order_id = @order_id ORDER BY id;

-- name: SetOrderStatus :exec
UPDATE orders SET status = @status, updated_at = now() WHERE id = @id;

-- name: SetPaymentStatusByOrder :exec
UPDATE payments SET status = @status, updated_at = now() WHERE order_id = @order_id AND status = 'pending';

-- name: LockVariantsForCheckout :many
-- Urutan id naik wajib (aturan urutan lock); hanya baris varian yang dikunci.
SELECT v.id, v.sku, v.size, v.color, sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, @at::timestamptz)::bigint AS price, v.stock, p.name AS product_name, p.images
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE v.id = ANY(@ids::bigint[])
ORDER BY v.id
FOR UPDATE OF v;

-- name: InsertOrder :one
INSERT INTO orders (user_id, customer_email, customer_name, status, recipient_name, phone, address, district, city,
  province, postal_code, area_id, shipping_courier, shipping_service, subtotal, item_discount, shipping_cost,
  shipping_discount, total, voucher_code)
VALUES (@user_id, @customer_email, @customer_name, 'pending_payment', @recipient_name, @phone, @address, @district, @city,
  @province, @postal_code, @area_id, @shipping_courier, @shipping_service, @subtotal, @item_discount, @shipping_cost,
  @shipping_discount, @total, @voucher_code)
RETURNING id;

-- name: InsertOrderItem :one
INSERT INTO order_items (order_id, variant_id, product_name, sku, size, color, image_url, unit_price, quantity)
VALUES (@order_id, @variant_id, @product_name, @sku, @size, @color, @image_url, @unit_price, @quantity)
RETURNING id;

-- name: InsertPayment :one
INSERT INTO payments (order_id, provider, reference, status, amount, expires_at)
VALUES (@order_id, @provider, @reference, 'pending', @amount, @expires_at)
RETURNING id;

-- name: SetPaymentProviderInfo :exec
UPDATE payments SET redirect_url = @redirect_url, provider_reference = @provider_reference, updated_at = now()
WHERE id = @id;

-- name: GetPaymentByReference :one
SELECT * FROM payments WHERE provider = @provider AND reference = @reference;

-- name: GetPaymentForUpdate :one
SELECT * FROM payments WHERE id = @id FOR UPDATE;

-- name: UpdatePaymentPaid :exec
UPDATE payments SET status = 'paid', paid_at = @paid_at, raw_payload = @raw_payload, updated_at = now() WHERE id = @id;

-- name: ListExpiredPendingOrders :many
SELECT o.id FROM orders o JOIN payments p ON p.order_id = o.id
WHERE o.status = 'pending_payment' AND p.status = 'pending' AND p.expires_at < @now
ORDER BY p.expires_at LIMIT 50 FOR UPDATE OF o SKIP LOCKED;

-- name: GetShipmentByTracking :one
SELECT * FROM shipments WHERE provider = @provider AND tracking_number = @tracking_number;

-- name: GetShipmentForUpdate :one
SELECT * FROM shipments WHERE id = @id FOR UPDATE;

-- name: UpdateShipmentStatus :exec
UPDATE shipments SET status = @status, updated_at = now() WHERE id = @id;

-- name: SetOrderDelivered :exec
UPDATE orders SET status = 'delivered', delivered_at = @delivered_at, updated_at = now() WHERE id = @id;

-- name: ListOrdersByUser :many
SELECT o.id, o.status, o.total, o.created_at,
  COALESCE((SELECT SUM(i.quantity) FROM order_items i WHERE i.order_id = o.id), 0)::bigint AS item_count,
  (SELECT count(*) FROM order_items i JOIN product_variants v ON v.id = i.variant_id
   WHERE i.order_id = o.id AND o.status = 'delivered'
     AND NOT EXISTS (SELECT 1 FROM product_reviews r WHERE r.order_item_id = i.id)) AS to_review
FROM orders o WHERE o.user_id = @user_id
ORDER BY o.created_at DESC, o.id DESC LIMIT @lim OFFSET @off;

-- name: CountOrdersByUser :one
SELECT count(*) FROM orders WHERE user_id = @user_id;

-- name: GetOrderByIDAndUser :one
SELECT * FROM orders WHERE id = @id AND user_id = @user_id;

-- name: ListShipmentByOrder :many
SELECT * FROM shipments WHERE order_id = @order_id;

-- name: GetPaymentByOrder :one
SELECT * FROM payments WHERE order_id = @order_id;

-- name: ListOrderEvents :many
SELECT * FROM order_events WHERE order_id = @order_id ORDER BY created_at, id;

-- name: ListRefundsByOrder :many
SELECT * FROM refunds WHERE order_id = @order_id ORDER BY created_at, id;

-- name: ListReturnsByOrder :many
SELECT * FROM return_requests WHERE order_id = @order_id ORDER BY requested_at, id;

-- name: GetOrderByID :one
SELECT * FROM orders WHERE id = @id;

-- name: ListOrdersAdmin :many
-- status kosong = semua. q_email kosong = tanpa pencarian; selain itu cocok id persis (q_id, 0 = bukan angka)
-- atau email ILIKE (q_email sudah di-escape pemanggil).
SELECT id, status, customer_email, total, created_at FROM orders
WHERE (@status::text = '' OR status = @status::text)
  AND (@q_email::text = '' OR id = @q_id::bigint OR customer_email ILIKE '%' || @q_email::text || '%')
ORDER BY created_at DESC, id DESC LIMIT @lim OFFSET @off;

-- name: CountOrdersAdmin :one
SELECT count(*) FROM orders
WHERE (@status::text = '' OR status = @status::text)
  AND (@q_email::text = '' OR id = @q_id::bigint OR customer_email ILIKE '%' || @q_email::text || '%');

-- name: InsertShipment :one
INSERT INTO shipments (order_id, provider, courier, service, cost, tracking_number, provider_reference, status)
VALUES (@order_id, @provider, @courier, @service, @cost, @tracking_number, @provider_reference, @status)
RETURNING id;

-- name: ListRecentAddresses :many
-- Alamat dari pesanan sebelumnya, terbaru dulu, tanpa duplikat.
SELECT recipient_name, phone, address, district, city, province, postal_code FROM (
  SELECT DISTINCT ON (lower(o.recipient_name), o.phone, lower(o.address), o.postal_code)
    o.id, o.recipient_name, o.phone, o.address, o.district, o.city, o.province, o.postal_code, o.created_at
  FROM orders o WHERE o.user_id = @user_id
  ORDER BY lower(o.recipient_name), o.phone, lower(o.address), o.postal_code, o.created_at DESC, o.id DESC
) t ORDER BY created_at DESC, id DESC LIMIT 5;

-- name: ExportOrders :many
-- Untuk ekspor CSV. from_at inklusif, to_at eksklusif; saringan sama dengan ListOrdersAdmin.
SELECT o.id, o.created_at, o.status, o.recipient_name, o.customer_email, o.phone, o.address, o.district, o.city, o.province, o.postal_code,
  o.subtotal, o.item_discount, o.shipping_discount, o.shipping_cost, o.total, o.refunded_amount, o.voucher_code,
  o.shipping_courier, o.shipping_service, COALESCE(s.tracking_number, '')::text AS tracking_number
FROM orders o LEFT JOIN shipments s ON s.order_id = o.id
WHERE o.created_at >= @from_at AND o.created_at < @to_at
  AND (@status::text = '' OR o.status = @status::text)
  AND (@q_email::text = '' OR o.id = @q_id::bigint OR o.customer_email ILIKE '%' || @q_email::text || '%')
ORDER BY o.created_at, o.id LIMIT @lim;

-- name: ListItemsForExport :many
SELECT order_id, product_name, size, color, quantity FROM order_items WHERE order_id = ANY(@ids::bigint[]) ORDER BY order_id, id;
