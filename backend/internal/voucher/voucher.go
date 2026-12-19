// Package voucher berisi aturan voucher tanpa database: validasi kode, kuota, dan perhitungan potongan.
package voucher

import (
	"strings"
	"time"
)

const (
	TypePercentage   = "percentage"
	TypeFixed        = "fixed"
	TypeFreeShipping = "free_shipping"
)

// Voucher adalah data voucher yang dibaca dari database.
type Voucher struct {
	ID           int64
	Code, Type   string
	Value        int64
	MaxDiscount  *int64
	MinSubtotal  int64
	StartsAt     time.Time
	EndsAt       time.Time
	UsageLimit   *int64
	PerUserLimit *int64
	IsActive     bool
}

// Error berisi kode error yang stabil dan pesan untuk pengguna dalam bahasa Indonesia.
type Error struct{ Code, Message string }

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func errOf(code, msg string) *Error { return &Error{Code: code, Message: msg} }

// ErrNotFound dipakai pemanggil ketika kode voucher tidak ada di database.
var ErrNotFound = errOf("voucher_not_found", "Kode voucher tidak ditemukan")

// Validate memeriksa voucher berurutan: aktif, mulai, berakhir, minimum belanja, kuota total, kuota per user.
// usedTotal dan usedByUser adalah jumlah pemakaian yang sudah berjalan (tidak termasuk order ini).
// Mengembalikan nil jika voucher bisa dipakai.
func Validate(v Voucher, now time.Time, subtotal, usedTotal, usedByUser int64) *Error {
	switch {
	case !v.IsActive:
		return errOf("voucher_inactive", "Voucher tidak aktif")
	case now.Before(v.StartsAt):
		return errOf("voucher_not_started", "Voucher belum berlaku")
	case now.After(v.EndsAt):
		return errOf("voucher_expired", "Voucher sudah kedaluwarsa")
	case subtotal < v.MinSubtotal:
		return errOf("voucher_min_subtotal", "Belanja belum mencapai minimum untuk voucher ini")
	case v.UsageLimit != nil && usedTotal >= *v.UsageLimit:
		return errOf("voucher_usage_limit", "Kuota voucher sudah habis")
	case v.PerUserLimit != nil && usedByUser >= *v.PerUserLimit:
		return errOf("voucher_user_limit", "Anda sudah mencapai batas pemakaian voucher ini")
	}
	return nil
}

// Compute menghitung potongan barang dan ongkir. Hasil tidak pernah negatif dan tidak melebihi subtotal atau ongkir.
func Compute(v Voucher, subtotal, shipping int64) (itemDiscount, shippingDiscount int64) {
	switch v.Type {
	case TypePercentage:
		// subtotal*Value/100 dihitung per bagian agar tidak overflow; Value dibatasi 1..100 oleh schema.
		itemDiscount = subtotal/100*v.Value + (subtotal%100)*v.Value/100
		itemDiscount = capMax(itemDiscount, v.MaxDiscount)
		itemDiscount = min(itemDiscount, subtotal)
	case TypeFixed:
		itemDiscount = min(v.Value, subtotal)
	case TypeFreeShipping:
		shippingDiscount = capMax(shipping, v.MaxDiscount)
		shippingDiscount = min(shippingDiscount, shipping)
	}
	return max(itemDiscount, 0), max(shippingDiscount, 0)
}

func capMax(amount int64, limit *int64) int64 {
	if limit != nil {
		return min(amount, *limit)
	}
	return amount
}

// NormalizeCode menyamakan kode voucher: spasi di tepi dibuang dan huruf dibesarkan.
func NormalizeCode(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }
