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

type ItemOpts struct {
	VariantID int64
	Quantity  int32
}

type OrderOpts struct {
	Status      string // default pending_payment
	UserID      string // default "u1"
	Items       []ItemOpts
	VoucherCode string // voucher harus sudah ada (MakeVoucher); dicatat sebagai redemption aktif
}

// MakeOrderWithItems menyisipkan order, item (snapshot dari varian), payment dan redemption opsional,
// lalu mengurangi stok varian seolah checkout. Payment berstatus pending kecuali order bukan pending_payment.
// Ongkir 10000, tanpa diskon barang.
func MakeOrderWithItems(t *testing.T, pool *pgxpool.Pool, o OrderOpts) int64 {
	t.Helper()
	ctx := context.Background()
	if o.Status == "" {
		o.Status = "pending_payment"
	}
	if o.UserID == "" {
		o.UserID = "u1"
	}
	type line struct {
		ItemOpts
		sku, size, color, name string
		price                  int64
	}
	var lines []line
	var subtotal int64
	for _, it := range o.Items {
		l := line{ItemOpts: it}
		err := pool.QueryRow(ctx, `SELECT v.sku, v.size, v.color, v.price, p.name FROM product_variants v
			JOIN products p ON p.id = v.product_id WHERE v.id = $1`, it.VariantID).Scan(&l.sku, &l.size, &l.color, &l.price, &l.name)
		if err != nil {
			t.Fatalf("MakeOrderWithItems varian %d: %v", it.VariantID, err)
		}
		subtotal += l.price * int64(it.Quantity)
		lines = append(lines, l)
	}
	const shipping = 10000
	var voucherCode any
	if o.VoucherCode != "" {
		voucherCode = o.VoucherCode
	}
	var orderID int64
	err := pool.QueryRow(ctx,
		`INSERT INTO orders (user_id, customer_email, status, recipient_name, phone, address, district, city, province,
		   postal_code, shipping_courier, shipping_service, subtotal, shipping_cost, total, voucher_code)
		 VALUES ($1, 'u@x.id', $2, 'Budi Santoso', '081234567890', 'Jl. Merdeka 1', 'Menteng', 'Jakarta Pusat',
		   'DKI Jakarta', '10310', 'DUMMY', 'REG', $3, $4, $5, $6) RETURNING id`,
		o.UserID, o.Status, subtotal, shipping, subtotal+shipping, voucherCode).Scan(&orderID)
	if err != nil {
		t.Fatalf("MakeOrderWithItems order: %v", err)
	}
	for _, l := range lines {
		if _, err := pool.Exec(ctx, `INSERT INTO order_items (order_id, variant_id, product_name, sku, size, color, unit_price, quantity)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, orderID, l.VariantID, l.name, l.sku, l.size, l.color, l.price, l.Quantity); err != nil {
			t.Fatalf("MakeOrderWithItems item: %v", err)
		}
		if _, err := pool.Exec(ctx, `UPDATE product_variants SET stock = stock - $2 WHERE id = $1`, l.VariantID, l.Quantity); err != nil {
			t.Fatalf("MakeOrderWithItems stok varian %d: %v", l.VariantID, err)
		}
	}
	payStatus := "pending"
	if o.Status != "pending_payment" && o.Status != "cancelled" {
		payStatus = "paid"
	}
	if _, err := pool.Exec(ctx, `INSERT INTO payments (order_id, provider, reference, status, amount, expires_at)
		VALUES ($1, 'dummy', $2, $3, $4, now() + interval '30 minutes')`,
		orderID, fmt.Sprintf("PAY-%d", seq.Add(1)), payStatus, subtotal+shipping); err != nil {
		t.Fatalf("MakeOrderWithItems payment: %v", err)
	}
	if o.VoucherCode != "" {
		if _, err := pool.Exec(ctx, `INSERT INTO voucher_redemptions (voucher_id, order_id, user_id, discount_amount)
			SELECT id, $2, $3, 0 FROM vouchers WHERE code = $1`, o.VoucherCode, orderID, o.UserID); err != nil {
			t.Fatalf("MakeOrderWithItems redemption: %v", err)
		}
	}
	return orderID
}

// MakeReturn menyisipkan retur untuk order dengan status tertentu dan satu item (item pertama order, jumlah 1).
func MakeReturn(t *testing.T, pool *pgxpool.Pool, orderID int64, status string) int64 {
	t.Helper()
	ctx := context.Background()
	var userID string
	if err := pool.QueryRow(ctx, `SELECT user_id FROM orders WHERE id = $1`, orderID).Scan(&userID); err != nil {
		t.Fatalf("MakeReturn order %d: %v", orderID, err)
	}
	var id int64
	err := pool.QueryRow(ctx, `INSERT INTO return_requests (order_id, user_id, status, reason, description)
		VALUES ($1, $2, $3, 'damaged', 'Barang rusak saat dibuka') RETURNING id`, orderID, userID, status).Scan(&id)
	if err != nil {
		t.Fatalf("MakeReturn: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO return_request_items (return_request_id, order_item_id, quantity)
		SELECT $1, id, 1 FROM order_items WHERE order_id = $2 ORDER BY id LIMIT 1`, id, orderID); err != nil {
		t.Fatalf("MakeReturn item: %v", err)
	}
	return id
}
