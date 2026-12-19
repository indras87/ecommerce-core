// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: vouchers.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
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

const countVouchers = `-- name: CountVouchers :one
SELECT COUNT(*) FROM vouchers
`

func (q *Queries) CountVouchers(ctx context.Context) (int64, error) {
	row := q.db.QueryRow(ctx, countVouchers)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const createVoucher = `-- name: CreateVoucher :one
INSERT INTO vouchers (code, type, value, max_discount, min_subtotal, starts_at, ends_at, usage_limit, per_user_limit, is_active)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, code, type, value, max_discount, min_subtotal, starts_at, ends_at, usage_limit, per_user_limit, is_active, created_at, updated_at
`

type CreateVoucherParams struct {
	Code         string
	Type         string
	Value        int64
	MaxDiscount  pgtype.Int8
	MinSubtotal  int64
	StartsAt     pgtype.Timestamptz
	EndsAt       pgtype.Timestamptz
	UsageLimit   pgtype.Int4
	PerUserLimit pgtype.Int4
	IsActive     bool
}

func (q *Queries) CreateVoucher(ctx context.Context, arg CreateVoucherParams) (Voucher, error) {
	row := q.db.QueryRow(ctx, createVoucher,
		arg.Code,
		arg.Type,
		arg.Value,
		arg.MaxDiscount,
		arg.MinSubtotal,
		arg.StartsAt,
		arg.EndsAt,
		arg.UsageLimit,
		arg.PerUserLimit,
		arg.IsActive,
	)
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

const deleteVoucher = `-- name: DeleteVoucher :execrows
DELETE FROM vouchers WHERE id = $1
`

func (q *Queries) DeleteVoucher(ctx context.Context, id int64) (int64, error) {
	result, err := q.db.Exec(ctx, deleteVoucher, id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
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

const getVoucherByID = `-- name: GetVoucherByID :one
SELECT v.id, v.code, v.type, v.value, v.max_discount, v.min_subtotal, v.starts_at, v.ends_at, v.usage_limit, v.per_user_limit, v.is_active, v.created_at, v.updated_at,
       (SELECT COUNT(*) FROM voucher_redemptions r WHERE r.voucher_id = v.id AND r.released_at IS NULL)::bigint AS used_count
FROM vouchers v
WHERE v.id = $1
`

type GetVoucherByIDRow struct {
	ID           int64
	Code         string
	Type         string
	Value        int64
	MaxDiscount  pgtype.Int8
	MinSubtotal  int64
	StartsAt     pgtype.Timestamptz
	EndsAt       pgtype.Timestamptz
	UsageLimit   pgtype.Int4
	PerUserLimit pgtype.Int4
	IsActive     bool
	CreatedAt    pgtype.Timestamptz
	UpdatedAt    pgtype.Timestamptz
	UsedCount    int64
}

func (q *Queries) GetVoucherByID(ctx context.Context, id int64) (GetVoucherByIDRow, error) {
	row := q.db.QueryRow(ctx, getVoucherByID, id)
	var i GetVoucherByIDRow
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
		&i.UsedCount,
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

const listVouchers = `-- name: ListVouchers :many
SELECT v.id, v.code, v.type, v.value, v.max_discount, v.min_subtotal, v.starts_at, v.ends_at, v.usage_limit, v.per_user_limit, v.is_active, v.created_at, v.updated_at,
       (SELECT COUNT(*) FROM voucher_redemptions r WHERE r.voucher_id = v.id AND r.released_at IS NULL)::bigint AS used_count
FROM vouchers v
ORDER BY v.id DESC
LIMIT $2 OFFSET $1
`

type ListVouchersParams struct {
	Off int32
	Lim int32
}

type ListVouchersRow struct {
	ID           int64
	Code         string
	Type         string
	Value        int64
	MaxDiscount  pgtype.Int8
	MinSubtotal  int64
	StartsAt     pgtype.Timestamptz
	EndsAt       pgtype.Timestamptz
	UsageLimit   pgtype.Int4
	PerUserLimit pgtype.Int4
	IsActive     bool
	CreatedAt    pgtype.Timestamptz
	UpdatedAt    pgtype.Timestamptz
	UsedCount    int64
}

func (q *Queries) ListVouchers(ctx context.Context, arg ListVouchersParams) ([]ListVouchersRow, error) {
	rows, err := q.db.Query(ctx, listVouchers, arg.Off, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListVouchersRow{}
	for rows.Next() {
		var i ListVouchersRow
		if err := rows.Scan(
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
			&i.UsedCount,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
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

const updateVoucher = `-- name: UpdateVoucher :one
UPDATE vouchers
SET type = $1, value = $2, max_discount = $3, min_subtotal = $4,
    starts_at = $5, ends_at = $6, usage_limit = $7, per_user_limit = $8,
    is_active = $9, updated_at = now()
WHERE id = $10
RETURNING id, code, type, value, max_discount, min_subtotal, starts_at, ends_at, usage_limit, per_user_limit, is_active, created_at, updated_at
`

type UpdateVoucherParams struct {
	Type         string
	Value        int64
	MaxDiscount  pgtype.Int8
	MinSubtotal  int64
	StartsAt     pgtype.Timestamptz
	EndsAt       pgtype.Timestamptz
	UsageLimit   pgtype.Int4
	PerUserLimit pgtype.Int4
	IsActive     bool
	ID           int64
}

func (q *Queries) UpdateVoucher(ctx context.Context, arg UpdateVoucherParams) (Voucher, error) {
	row := q.db.QueryRow(ctx, updateVoucher,
		arg.Type,
		arg.Value,
		arg.MaxDiscount,
		arg.MinSubtotal,
		arg.StartsAt,
		arg.EndsAt,
		arg.UsageLimit,
		arg.PerUserLimit,
		arg.IsActive,
		arg.ID,
	)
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
