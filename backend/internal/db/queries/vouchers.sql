-- name: GetVoucherByCode :one
SELECT * FROM vouchers WHERE code = @code;

-- name: GetVoucherByCodeForUpdate :one
SELECT * FROM vouchers WHERE code = @code FOR UPDATE;

-- name: CountActiveRedemptions :one
SELECT COUNT(*) FROM voucher_redemptions WHERE voucher_id = @voucher_id AND released_at IS NULL;

-- name: CountActiveRedemptionsByUser :one
SELECT COUNT(*) FROM voucher_redemptions
WHERE voucher_id = @voucher_id AND user_id = @user_id AND released_at IS NULL;

-- name: InsertRedemption :one
INSERT INTO voucher_redemptions (voucher_id, order_id, user_id, discount_amount)
VALUES (@voucher_id, @order_id, @user_id, @discount_amount)
RETURNING *;

-- name: ReleaseRedemptionByOrder :execrows
UPDATE voucher_redemptions SET released_at = now() WHERE order_id = @order_id AND released_at IS NULL;

-- name: ListVouchers :many
SELECT v.*,
       (SELECT COUNT(*) FROM voucher_redemptions r WHERE r.voucher_id = v.id AND r.released_at IS NULL)::bigint AS used_count
FROM vouchers v
ORDER BY v.id DESC
LIMIT @lim OFFSET @off;

-- name: CountVouchers :one
SELECT COUNT(*) FROM vouchers;

-- name: GetVoucherByID :one
SELECT v.*,
       (SELECT COUNT(*) FROM voucher_redemptions r WHERE r.voucher_id = v.id AND r.released_at IS NULL)::bigint AS used_count
FROM vouchers v
WHERE v.id = @id;

-- name: CreateVoucher :one
INSERT INTO vouchers (code, type, value, max_discount, min_subtotal, starts_at, ends_at, usage_limit, per_user_limit, is_active)
VALUES (@code, @type, @value, @max_discount, @min_subtotal, @starts_at, @ends_at, @usage_limit, @per_user_limit, @is_active)
RETURNING *;

-- name: UpdateVoucher :one
UPDATE vouchers
SET type = @type, value = @value, max_discount = @max_discount, min_subtotal = @min_subtotal,
    starts_at = @starts_at, ends_at = @ends_at, usage_limit = @usage_limit, per_user_limit = @per_user_limit,
    is_active = @is_active, updated_at = now()
WHERE id = @id
RETURNING *;

-- name: DeleteVoucher :execrows
DELETE FROM vouchers WHERE id = @id;
