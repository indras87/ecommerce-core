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
