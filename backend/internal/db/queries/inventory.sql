-- name: ApplyStockDelta :one
UPDATE product_variants SET stock = stock + @delta::int, updated_at = now()
WHERE id = @id AND stock + @delta::int >= 0
RETURNING stock;

-- name: VariantExists :one
SELECT EXISTS (SELECT 1 FROM product_variants WHERE id = @id);

-- name: InsertMovement :exec
INSERT INTO inventory_movements (variant_id, delta, reason, order_id, return_request_id, admin_user_id, note, stock_after)
VALUES (@variant_id, @delta, @reason, @order_id, @return_request_id, @admin_user_id, @note, @stock_after);
