-- name: SumRefundsByOrder :one
-- Jumlah refund succeeded dan pending terpisah; keduanya mengurangi sisa yang bisa direfund.
SELECT COALESCE(SUM(amount) FILTER (WHERE status = 'succeeded'), 0)::bigint AS succeeded,
       COALESCE(SUM(amount) FILTER (WHERE status = 'pending'), 0)::bigint AS pending
FROM refunds WHERE order_id = @order_id;

-- name: InsertRefund :one
INSERT INTO refunds (order_id, payment_id, return_request_id, amount, reason, status, admin_user_id)
VALUES (@order_id, @payment_id, @return_request_id, @amount, @reason, 'pending', @admin_user_id)
RETURNING *;

-- name: InsertRefundItem :exec
INSERT INTO refund_items (refund_id, order_item_id, quantity) VALUES (@refund_id, @order_item_id, @quantity);

-- name: GetRefund :one
SELECT * FROM refunds WHERE id = @id;

-- name: GetRefundForUpdate :one
SELECT * FROM refunds WHERE id = @id FOR UPDATE;

-- name: SetRefundResult :one
-- provider_reference kosong tidak menimpa nilai yang sudah ada.
UPDATE refunds SET status = @status, provider_reference = COALESCE(NULLIF(@provider_reference::text, ''), provider_reference), updated_at = now()
WHERE id = @id
RETURNING *;

-- name: GetRefundByProviderRef :one
SELECT r.id FROM refunds r JOIN payments p ON p.id = r.payment_id
WHERE p.provider = @provider AND r.provider_reference = @provider_reference
ORDER BY r.id LIMIT 1;

-- name: GetPendingRestockByOrderItem :many
SELECT ri.order_item_id, SUM(ri.quantity)::bigint AS quantity
FROM refund_items ri JOIN refunds r ON r.id = ri.refund_id
WHERE r.order_id = @order_id AND r.status = 'pending'
GROUP BY ri.order_item_id;

-- name: ListRefundItemsForRestock :many
SELECT ri.order_item_id, ri.quantity, oi.variant_id
FROM refund_items ri JOIN order_items oi ON oi.id = ri.order_item_id
WHERE ri.refund_id = @refund_id
ORDER BY oi.variant_id, ri.id;

-- name: AddRestockedQty :exec
UPDATE order_items SET restocked_qty = restocked_qty + @quantity WHERE id = @id;

-- name: AddOrderRefundedAmount :exec
UPDATE orders SET refunded_amount = refunded_amount + @amount, updated_at = now() WHERE id = @id;

-- name: SetPaymentRefundStatus :exec
UPDATE payments SET status = @status, updated_at = now() WHERE order_id = @order_id;

-- name: GetReturnForUpdate :one
SELECT * FROM return_requests WHERE id = @id FOR UPDATE;

-- name: CountActiveRefundsByReturn :one
SELECT count(*) FROM refunds WHERE return_request_id = @return_request_id AND status IN ('pending', 'succeeded');

-- name: MarkReturnRefunded :execrows
UPDATE return_requests SET status = 'refunded', refunded_at = now(), updated_at = now()
WHERE id = @id AND status = 'received';
