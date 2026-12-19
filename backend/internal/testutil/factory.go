package testutil

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// MakeCategory menyisipkan kategori dan mengembalikan id-nya. Nama diambil dari slug.
func MakeCategory(t *testing.T, pool *pgxpool.Pool, slug string) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO categories (name, slug) VALUES ($1, $1) RETURNING id`, slug).Scan(&id)
	if err != nil {
		t.Fatalf("MakeCategory %q: %v", slug, err)
	}
	return id
}

var seq atomic.Int64

// MakeProduct menyisipkan produk. categoryID 0 berarti buat kategori baru.
func MakeProduct(t *testing.T, pool *pgxpool.Pool, categoryID int64) int64 {
	t.Helper()
	n := seq.Add(1)
	if categoryID == 0 {
		categoryID = MakeCategory(t, pool, fmt.Sprintf("kategori-%d", n))
	}
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO products (name, slug, short_description, description, category_id, weight_grams)
		 VALUES ($1, $2, 'Produk uji', 'Deskripsi produk uji', $3, 200) RETURNING id`,
		fmt.Sprintf("Produk %d", n), fmt.Sprintf("produk-%d", n), categoryID).Scan(&id)
	if err != nil {
		t.Fatalf("MakeProduct: %v", err)
	}
	return id
}

type VariantOpts struct {
	ProductID        int64
	SKU, Size, Color string
	Price            int64
	Stock            int32
}

// MakeVariant menyisipkan varian langsung (tanpa movement). Field kosong diisi default unik.
func MakeVariant(t *testing.T, pool *pgxpool.Pool, o VariantOpts) int64 {
	t.Helper()
	n := seq.Add(1)
	if o.ProductID == 0 {
		o.ProductID = MakeProduct(t, pool, 0)
	}
	if o.SKU == "" {
		o.SKU = fmt.Sprintf("SKU-%d", n)
	}
	if o.Size == "" {
		o.Size = "M"
	}
	if o.Color == "" {
		o.Color = "black"
	}
	if o.Price == 0 {
		o.Price = 100000
	}
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO product_variants (product_id, sku, size, color, price, stock)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		o.ProductID, o.SKU, o.Size, o.Color, o.Price, o.Stock).Scan(&id)
	if err != nil {
		t.Fatalf("MakeVariant: %v", err)
	}
	return id
}

type VoucherOpts struct {
	Code, Type       string
	Value            int64
	MaxDiscount      int64 // 0 = tanpa batas
	MinSubtotal      int64
	StartsAt, EndsAt time.Time
	UsageLimit       int  // 0 = tanpa batas
	PerUserLimit     int  // 0 = tanpa batas
	Inactive         bool // default voucher aktif
}

// MakeVoucher menyisipkan voucher dan mengembalikan id-nya. Default: persen 10, berlaku sekitar sekarang.
func MakeVoucher(t *testing.T, pool *pgxpool.Pool, o VoucherOpts) int64 {
	t.Helper()
	if o.Code == "" {
		o.Code = fmt.Sprintf("VCH%d", seq.Add(1))
	}
	if o.Type == "" {
		o.Type, o.Value = "percentage", 10
	}
	if o.StartsAt.IsZero() {
		o.StartsAt = time.Now().Add(-time.Hour)
	}
	if o.EndsAt.IsZero() {
		o.EndsAt = time.Now().Add(24 * time.Hour)
	}
	nullIf := func(n int64) any {
		if n == 0 {
			return nil
		}
		return n
	}
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO vouchers (code, type, value, max_discount, min_subtotal, starts_at, ends_at, usage_limit, per_user_limit, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		o.Code, o.Type, o.Value, nullIf(o.MaxDiscount), o.MinSubtotal, o.StartsAt, o.EndsAt,
		nullIf(int64(o.UsageLimit)), nullIf(int64(o.PerUserLimit)), !o.Inactive).Scan(&id)
	if err != nil {
		t.Fatalf("MakeVoucher: %v", err)
	}
	return id
}

// MakeOrderRow menyisipkan order minimal valid (pending_payment, subtotal 100000, ongkir 10000) tanpa item.
func MakeOrderRow(t *testing.T, pool *pgxpool.Pool, userID string) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO orders (user_id, customer_email, status, recipient_name, phone, address, district, city, province,
		   postal_code, shipping_courier, shipping_service, subtotal, shipping_cost, total)
		 VALUES ($1, 'u@x.id', 'pending_payment', 'Budi Santoso', '081234567890', 'Jl. Merdeka 1', 'Menteng',
		   'Jakarta Pusat', 'DKI Jakarta', '10310', 'DUMMY', 'REG', 100000, 10000, 110000) RETURNING id`, userID).Scan(&id)
	if err != nil {
		t.Fatalf("MakeOrderRow: %v", err)
	}
	return id
}
