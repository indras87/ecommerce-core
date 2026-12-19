// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: vouchers.sql

package gen

import (
	"context"
)

const countActiveRedemptions = `-- name: CountActiveRedemptions :one
SELECT COUNT(*) FROM voucher_redemptions WHERE voucher_id = $1 AND released_at IS NULL
`

func (q *Queries) CountActiveRedemptions(ctx context.Context, voucherID int64) (int64, error) {
	row := q.db.QueryRow(ctx, countActiveRedemptions, voucherID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const countActiveRedemptionsByUser = `-- name: CountActiveRedemptionsByUser :one
SELECT COUNT(*) FROM voucher_redemptions
WHERE voucher_id = $1 AND user_id = $2 AND released_at IS NULL
`

type CountActiveRedemptionsByUserParams struct {
	VoucherID int64
	UserID    string
}

func (q *Queries) CountActiveRedemptionsByUser(ctx context.Context, arg CountActiveRedemptionsByUserParams) (int64, error) {
	row := q.db.QueryRow(ctx, countActiveRedemptionsByUser, arg.VoucherID, arg.UserID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const getVoucherByCode = `-- name: GetVoucherByCode :one
SELECT id, code, type, value, max_discount, min_subtotal, starts_at, ends_at, usage_limit, per_user_limit, is_active, created_at, updated_at FROM vouchers WHERE code = $1
`

func (q *Queries) GetVoucherByCode(ctx context.Context, code string) (Voucher, error) {
	row := q.db.QueryRow(ctx, getVoucherByCode, code)
	var i Voucher
	err := row.Scan(
		&i.ID,
		&i.Code,
		&i.Type,
		&i.Value,
		&i.MaxDiscount,
		&i.MinSubtotal,
		&i.StartsAt,
		&i.EndsAt,
		&i.UsageLimit,
		&i.PerUserLimit,
		&i.IsActive,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const getVoucherByCodeForUpdate = `-- name: GetVoucherByCodeForUpdate :one
SELECT id, code, type, value, max_discount, min_subtotal, starts_at, ends_at, usage_limit, per_user_limit, is_active, created_at, updated_at FROM vouchers WHERE code = $1 FOR UPDATE
`

func (q *Queries) GetVoucherByCodeForUpdate(ctx context.Context, code string) (Voucher, error) {
	row := q.db.QueryRow(ctx, getVoucherByCodeForUpdate, code)
	var i Voucher
	err := row.Scan(
		&i.ID,
		&i.Code,
		&i.Type,
		&i.Value,
		&i.MaxDiscount,
		&i.MinSubtotal,
		&i.StartsAt,
		&i.EndsAt,
		&i.UsageLimit,
		&i.PerUserLimit,
		&i.IsActive,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const insertRedemption = `-- name: InsertRedemption :one
INSERT INTO voucher_redemptions (voucher_id, order_id, user_id, discount_amount)
VALUES ($1, $2, $3, $4)
RETURNING id, voucher_id, order_id, user_id, discount_amount, released_at, created_at
`

type InsertRedemptionParams struct {
	VoucherID      int64
	OrderID        int64
	UserID         string
	DiscountAmount int64
}

func (q *Queries) InsertRedemption(ctx context.Context, arg InsertRedemptionParams) (VoucherRedemption, error) {
	row := q.db.QueryRow(ctx, insertRedemption,
		arg.VoucherID,
		arg.OrderID,
		arg.UserID,
		arg.DiscountAmount,
	)
	var i VoucherRedemption
	err := row.Scan(
		&i.ID,
		&i.VoucherID,
		&i.OrderID,
		&i.UserID,
		&i.DiscountAmount,
		&i.ReleasedAt,
		&i.CreatedAt,
	)
	return i, err
}

const releaseRedemptionByOrder = `-- name: ReleaseRedemptionByOrder :execrows
UPDATE voucher_redemptions SET released_at = now() WHERE order_id = $1 AND released_at IS NULL
`

func (q *Queries) ReleaseRedemptionByOrder(ctx context.Context, orderID int64) (int64, error) {
	result, err := q.db.Exec(ctx, releaseRedemptionByOrder, orderID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}
