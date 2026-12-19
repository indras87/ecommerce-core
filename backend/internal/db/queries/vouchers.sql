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
