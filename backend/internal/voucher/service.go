package voucher

import (
	"context"
	"errors"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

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

var (
	ErrCodeTaken  = errors.New("voucher: code taken")
	ErrInUse      = errors.New("voucher: in use")
	ErrIDNotFound = errors.New("voucher: id not found")
)

// ValidationError menunjuk field input admin yang salah.
type ValidationError struct{ Field, Message string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

var codeRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

const maxInt4 = 1<<31 - 1

// Input adalah isi voucher yang diatur admin. Kode hanya ada di CreateInput karena tidak bisa diubah.
type Input struct {
	Type         string    `json:"type"`
	Value        int64     `json:"value"`
	MaxDiscount  *int64    `json:"maxDiscount"`
	MinSubtotal  int64     `json:"minSubtotal"`
	StartsAt     time.Time `json:"startsAt"`
	EndsAt       time.Time `json:"endsAt"`
	UsageLimit   *int64    `json:"usageLimit"`
	PerUserLimit *int64    `json:"perUserLimit"`
	IsActive     *bool     `json:"isActive"` // kosong = aktif
}

type CreateInput struct {
	Code string `json:"code"`
	Input
}

func (in Input) Validate() error {
	switch in.Type {
	case TypePercentage:
		if in.Value < 1 || in.Value > 100 {
			return &ValidationError{"value", "persen harus 1 sampai 100"}
		}
	case TypeFixed:
		if in.Value < 1 || in.Value > 100000000 {
			return &ValidationError{"value", "nominal harus 1 sampai 100000000"}
		}
	case TypeFreeShipping:
		if in.Value != 0 {
			return &ValidationError{"value", "gratis ongkir harus bernilai 0"}
		}
	default:
		return &ValidationError{"type", "harus percentage, fixed atau free_shipping"}
	}
	if in.MaxDiscount != nil {
		if in.Type == TypeFixed {
			return &ValidationError{"maxDiscount", "tidak berlaku untuk voucher nominal"}
		}
		if *in.MaxDiscount < 1 || *in.MaxDiscount > 100000000 {
			return &ValidationError{"maxDiscount", "harus 1 sampai 100000000"}
		}
	}
	if in.MinSubtotal < 0 || in.MinSubtotal > 100000000000 {
		return &ValidationError{"minSubtotal", "harus 0 atau lebih"}
	}
	if in.StartsAt.IsZero() || in.EndsAt.IsZero() || !in.StartsAt.Before(in.EndsAt) {
		return &ValidationError{"endsAt", "startsAt dan endsAt wajib diisi dan startsAt harus sebelum endsAt"}
	}
	for field, limit := range map[string]*int64{"usageLimit": in.UsageLimit, "perUserLimit": in.PerUserLimit} {
		if limit != nil && (*limit < 1 || *limit > maxInt4) {
			return &ValidationError{field, "harus 1 atau lebih"}
		}
	}
	return nil
}

func (in CreateInput) Validate() error {
	code := NormalizeCode(in.Code)
	if n := utf8.RuneCountInString(code); n < 3 || n > 32 || !codeRe.MatchString(code) {
		return &ValidationError{"code", "harus 3 sampai 32 karakter huruf, angka, strip atau garis bawah"}
	}
	return in.Input.Validate()
}

func int8Of(p *int64) pgtype.Int8 {
	if p == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *p, Valid: true}
}

func int4Of(p *int64) pgtype.Int4 {
	if p == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*p), Valid: true}
}

func (in Input) active() bool { return in.IsActive == nil || *in.IsActive }

// Admin adalah voucher beserta jumlah pemakaian aktif (redemption yang belum dilepas).
type Admin struct {
	Voucher
	CreatedAt time.Time
	UsedCount int64
}

func adminOf(r gen.Voucher, used int64) Admin {
	return Admin{Voucher: fromRow(r), CreatedAt: r.CreatedAt.Time, UsedCount: used}
}

func Create(ctx context.Context, q *gen.Queries, in CreateInput) (Admin, error) {
	if err := in.Validate(); err != nil {
		return Admin{}, err
	}
	row, err := q.CreateVoucher(ctx, gen.CreateVoucherParams{
		Code: NormalizeCode(in.Code), Type: in.Type, Value: in.Value, MaxDiscount: int8Of(in.MaxDiscount),
		MinSubtotal: in.MinSubtotal, StartsAt: pgtype.Timestamptz{Time: in.StartsAt, Valid: true},
		EndsAt: pgtype.Timestamptz{Time: in.EndsAt, Valid: true}, UsageLimit: int4Of(in.UsageLimit),
		PerUserLimit: int4Of(in.PerUserLimit), IsActive: in.active(),
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "vouchers_code_key" {
		return Admin{}, ErrCodeTaken
	}
	if err != nil {
		return Admin{}, err
	}
	return adminOf(row, 0), nil
}

func Update(ctx context.Context, q *gen.Queries, id int64, in Input) (Admin, error) {
	if err := in.Validate(); err != nil {
		return Admin{}, err
	}
	_, err := q.UpdateVoucher(ctx, gen.UpdateVoucherParams{
		ID: id, Type: in.Type, Value: in.Value, MaxDiscount: int8Of(in.MaxDiscount), MinSubtotal: in.MinSubtotal,
		StartsAt: pgtype.Timestamptz{Time: in.StartsAt, Valid: true}, EndsAt: pgtype.Timestamptz{Time: in.EndsAt, Valid: true},
		UsageLimit: int4Of(in.UsageLimit), PerUserLimit: int4Of(in.PerUserLimit), IsActive: in.active(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Admin{}, ErrIDNotFound
	}
	if err != nil {
		return Admin{}, err
	}
	return Get(ctx, q, id)
}

func Get(ctx context.Context, q *gen.Queries, id int64) (Admin, error) {
	r, err := q.GetVoucherByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Admin{}, ErrIDNotFound
	}
	if err != nil {
		return Admin{}, err
	}
	return adminOf(gen.Voucher{
		ID: r.ID, Code: r.Code, Type: r.Type, Value: r.Value, MaxDiscount: r.MaxDiscount, MinSubtotal: r.MinSubtotal,
		StartsAt: r.StartsAt, EndsAt: r.EndsAt, UsageLimit: r.UsageLimit, PerUserLimit: r.PerUserLimit,
		IsActive: r.IsActive, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}, r.UsedCount), nil
}

func List(ctx context.Context, q *gen.Queries, limit, offset int) ([]Admin, int64, error) {
	rows, err := q.ListVouchers(ctx, gen.ListVouchersParams{Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.CountVouchers(ctx)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Admin, len(rows))
	for i, r := range rows {
		out[i] = adminOf(gen.Voucher{
			ID: r.ID, Code: r.Code, Type: r.Type, Value: r.Value, MaxDiscount: r.MaxDiscount, MinSubtotal: r.MinSubtotal,
			StartsAt: r.StartsAt, EndsAt: r.EndsAt, UsageLimit: r.UsageLimit, PerUserLimit: r.PerUserLimit,
			IsActive: r.IsActive, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		}, r.UsedCount)
	}
	return out, total, nil
}

// Delete menghapus voucher yang belum pernah dipakai. Foreign key dari voucher_redemptions
// (RESTRICT) menolak penghapusan secara atomik, termasuk redemption yang sudah dilepas.
func Delete(ctx context.Context, q *gen.Queries, id int64) error {
	n, err := q.DeleteVoucher(ctx, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrInUse
	}
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrIDNotFound
	}
	return nil
}
