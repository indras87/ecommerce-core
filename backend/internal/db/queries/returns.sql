-- name: InsertReturn :one
INSERT INTO return_requests (order_id, user_id, status, reason, description, photo_urls)
VALUES (@order_id, @user_id, 'requested', @reason, @description, @photo_urls::text[])
RETURNING id;

-- name: InsertReturnItem :exec
INSERT INTO return_request_items (return_request_id, order_item_id, quantity) VALUES (@return_request_id, @order_item_id, @quantity);

-- name: SumReturnedQtyByOrderItem :many
-- Jumlah yang sudah diajukan per item: retur rejected dan cancelled tidak dihitung.
SELECT rri.order_item_id, SUM(rri.quantity)::bigint AS quantity
FROM return_request_items rri JOIN return_requests rr ON rr.id = rri.return_request_id
WHERE rr.order_id = @order_id AND rr.status NOT IN ('rejected', 'cancelled')
GROUP BY rri.order_item_id;

-- name: GetReturnByID :one
SELECT * FROM return_requests WHERE id = @id;

-- name: GetReturnByIDAndUser :one
SELECT * FROM return_requests WHERE id = @id AND user_id = @user_id;

-- name: ListReturnItemsDetail :many
SELECT ri.id, ri.order_item_id, ri.quantity, ri.restock, oi.product_name, oi.size, oi.color, oi.unit_price, oi.variant_id
FROM return_request_items ri JOIN order_items oi ON oi.id = ri.order_item_id
WHERE ri.return_request_id = @return_request_id
ORDER BY ri.id;

-- name: ListReturnsByUser :many
SELECT id, order_id, status, reason, requested_at FROM return_requests
WHERE user_id = @user_id ORDER BY requested_at DESC, id DESC LIMIT @lim OFFSET @off;

-- name: CountReturnsByUser :one
SELECT count(*) FROM return_requests WHERE user_id = @user_id;

-- name: ListReturnsAdmin :many
-- status kosong = semua.
SELECT rr.id, rr.order_id, o.customer_email, rr.status, rr.reason, rr.requested_at
FROM return_requests rr JOIN orders o ON o.id = rr.order_id
WHERE (@status::text = '' OR rr.status = @status::text)
ORDER BY rr.requested_at DESC, rr.id DESC LIMIT @lim OFFSET @off;

-- name: CountReturnsAdmin :one
SELECT count(*) FROM return_requests WHERE (@status::text = '' OR status = @status::text);

-- Perubahan status bersyarat (WHERE status = dari); 0 baris berarti status sudah berubah.

-- name: MarkReturnCancelled :execrows
UPDATE return_requests SET status = 'cancelled', cancelled_at = now(), updated_at = now() WHERE id = @id AND status = 'requested';

-- name: MarkReturnApproved :execrows
UPDATE return_requests SET status = 'approved', approved_at = now(), admin_note = NULLIF(@note::text, ''), updated_at = now()
WHERE id = @id AND status = 'requested';

-- name: MarkReturnRejected :execrows
UPDATE return_requests SET status = 'rejected', rejected_at = now(), admin_note = @note::text, updated_at = now()
WHERE id = @id AND status = 'requested';

-- name: MarkReturnShippedBack :execrows
UPDATE return_requests SET status = 'shipped_back', shipped_back_at = now(), return_courier = @courier, return_tracking_number = @tracking_number, updated_at = now()
WHERE id = @id AND status = 'approved';

-- name: MarkReturnReceived :execrows
UPDATE return_requests SET status = 'received', received_at = now(), updated_at = now() WHERE id = @id AND status = 'shipped_back';

-- name: SetReturnItemRestock :exec
UPDATE return_request_items SET restock = @restock WHERE id = @id;
