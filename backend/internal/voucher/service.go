package voucher

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/db/gen"
)

// Result adalah voucher yang lolos validasi beserta potongannya.
type Result struct {
	Voucher          Voucher
	ItemDiscount     int64
	ShippingDiscount int64
}

func fromRow(r gen.Voucher) Voucher {
	v := Voucher{
		ID: r.ID, Code: r.Code, Type: r.Type, Value: r.Value, MinSubtotal: r.MinSubtotal,
		StartsAt: r.StartsAt.Time, EndsAt: r.EndsAt.Time, IsActive: r.IsActive,
	}
	if r.MaxDiscount.Valid {
		v.MaxDiscount = &r.MaxDiscount.Int64
	}
	if r.UsageLimit.Valid {
		n := int64(r.UsageLimit.Int32)
		v.UsageLimit = &n
	}
	if r.PerUserLimit.Valid {
		n := int64(r.PerUserLimit.Int32)
		v.PerUserLimit = &n
	}
	return v
}

// evaluate memvalidasi dan menghitung potongan. Error voucher dikembalikan sebagai *Error.
func evaluate(ctx context.Context, q *gen.Queries, row gen.Voucher, userID string, now time.Time, subtotal, shipping int64) (Result, error) {
	usedTotal, err := q.CountActiveRedemptions(ctx, row.ID)
	if err != nil {
		return Result{}, err
	}
	usedByUser, err := q.CountActiveRedemptionsByUser(ctx, gen.CountActiveRedemptionsByUserParams{VoucherID: row.ID, UserID: userID})
	if err != nil {
		return Result{}, err
	}
	v := fromRow(row)
	if verr := Validate(v, now, subtotal, usedTotal, usedByUser); verr != nil {
		return Result{}, verr
	}
	item, ship := Compute(v, subtotal, shipping)
	return Result{Voucher: v, ItemDiscount: item, ShippingDiscount: ship}, nil
}

// Preview memeriksa voucher tanpa lock, hanya untuk tampilan. Checkout memakai Claim.
func Preview(ctx context.Context, q *gen.Queries, code, userID string, now time.Time, subtotal, shipping int64) (Result, error) {
	row, err := q.GetVoucherByCode(ctx, NormalizeCode(code))
	if errors.Is(err, pgx.ErrNoRows) {
		return Result{}, ErrNotFound
	}
	if err != nil {
		return Result{}, err
	}
	return evaluate(ctx, q, row, userID, now, subtotal, shipping)
}

// Claim mengunci baris voucher lalu memvalidasi kuota dan menghitung potongan. Wajib dipanggil dalam
// transaksi (q terikat tx) dan satu-satunya fungsi yang mengunci voucher; dua klaim bersamaan
// diserialkan di lock ini sehingga kuota tidak terlewati. Panggil Record di transaksi yang sama.
func Claim(ctx context.Context, q *gen.Queries, code, userID string, now time.Time, subtotal, shipping int64) (Result, error) {
	row, err := q.GetVoucherByCodeForUpdate(ctx, NormalizeCode(code))
	if errors.Is(err, pgx.ErrNoRows) {
		return Result{}, ErrNotFound
	}
	if err != nil {
		return Result{}, err
	}
	return evaluate(ctx, q, row, userID, now, subtotal, shipping)
}

// Record mencatat pemakaian voucher untuk order yang baru dibuat di transaksi yang sama dengan Claim.
func Record(ctx context.Context, q *gen.Queries, res Result, orderID int64, userID string) error {
	_, err := q.InsertRedemption(ctx, gen.InsertRedemptionParams{
		VoucherID: res.Voucher.ID, OrderID: orderID, UserID: userID, DiscountAmount: res.ItemDiscount + res.ShippingDiscount,
	})
	return err
}

// Release melepas pemakaian voucher order. Mengembalikan true hanya pada pemanggilan yang benar-benar
// melepas; pemanggilan ulang atau order tanpa voucher mengembalikan false.
func Release(ctx context.Context, q *gen.Queries, orderID int64) (bool, error) {
	n, err := q.ReleaseRedemptionByOrder(ctx, orderID)
	return n > 0, err
}
