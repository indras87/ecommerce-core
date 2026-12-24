-- name: GetVariantStock :one
SELECT stock FROM product_variants WHERE id = @id;

-- name: CountWaitingAlerts :one
SELECT count(*) FROM stock_alerts WHERE user_id = @user_id AND sent_at IS NULL AND variant_id <> @except_variant_id;

-- name: AddStockAlert :exec
INSERT INTO stock_alerts (variant_id, user_id, email, name) VALUES (@variant_id, @user_id, @email, @name)
ON CONFLICT (variant_id, user_id) WHERE sent_at IS NULL DO NOTHING;

-- name: ClaimRestockAlerts :many
-- Ditandai terkirim sebelum email dikirim: paling banyak satu email per permintaan. SKIP LOCKED mencegah
-- dua proses mengambil baris yang sama.
UPDATE stock_alerts a SET sent_at = @sent_at
FROM product_variants v JOIN products p ON p.id = v.product_id
WHERE a.variant_id = v.id AND a.id IN (
  SELECT s.id FROM stock_alerts s JOIN product_variants sv ON sv.id = s.variant_id
  WHERE s.sent_at IS NULL AND sv.stock > 0 ORDER BY s.id LIMIT 50 FOR UPDATE OF s SKIP LOCKED)
RETURNING a.email, a.name, p.id AS product_id, p.name AS product_name, p.images, v.size, v.color;
