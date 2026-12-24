package order_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/testutil"
)

func saleVariant(t *testing.T, pool *pgxpool.Pool, price int64, percent int, start, end time.Time) (product, variant int64) {
	t.Helper()
	product = testutil.MakeProduct(t, pool, 0)
	variant = testutil.MakeVariant(t, pool, testutil.VariantOpts{ProductID: product, Price: price, Stock: 10})
	if _, err := pool.Exec(ctx, `UPDATE products SET sale_percent=$2, sale_starts_at=$3, sale_ends_at=$4 WHERE id=$1`, product, percent, start, end); err != nil {
		t.Fatal(err)
	}
	return product, variant
}

func TestSaleWindow(t *testing.T) {
	pool := testutil.NewDB(t)
	start := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	for at, want := range map[time.Time]int64{
		start.Add(-time.Second): 119000, start: 95200, end.Add(-time.Second): 95200, end: 119000,
	} {
		if got := scan[int64](t, pool, `SELECT sale_price(119000, 20::smallint, $1, $2, $3)`, start, end, at); got != want {
			t.Errorf("%v: %d, want %d", at, got, want)
		}
	}
	if got := scan[int64](t, pool, `SELECT sale_price(99999, 33::smallint, $1, $2, $1)`, start, end); got != 66900 {
		t.Errorf("pembulatan: %d", got)
	}
}

func TestCheckoutSalePriceAndVoucher(t *testing.T) {
	pool := testutil.NewDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	_, v := saleVariant(t, pool, 100000, 20, now.Add(-time.Hour), now.Add(time.Hour))
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "SEPULUH"})
	res, err := checkoutSvc(pool, now).Checkout(ctx, input("u1", "SEPULUH", order.Item{VariantID: v, Quantity: 2}))
	if err != nil {
		t.Fatal(err)
	}
	if got := scan[int64](t, pool, `SELECT unit_price FROM order_items WHERE order_id=$1`, res.OrderID); got != 80000 {
		t.Errorf("harga satuan %d", got)
	}
	if got := scan[int64](t, pool, `SELECT item_discount FROM orders WHERE id=$1`, res.OrderID); got != 16000 {
		t.Errorf("voucher dari harga promo: %d", got)
	}
}

func TestCheckoutPriceChanged(t *testing.T) {
	pool := testutil.NewDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	_, v := saleVariant(t, pool, 100000, 20, now.Add(-time.Hour), now.Add(time.Hour))
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "SEPULUH", UsageLimit: 1})
	item := order.Item{VariantID: v, Quantity: 1}
	// Pembeli melihat harga promo, lalu promo habis sebelum menekan Bayar.
	seen := int64(72000 + 10000)
	late := checkoutSvc(pool, now.Add(2*time.Hour))
	in := input("u1", "SEPULUH", item)
	in.ExpectedTotal = &seen
	var changed *order.PriceChangedError
	if _, err := late.Checkout(ctx, in); !errors.As(err, &changed) || changed.Total <= seen {
		t.Fatalf("harus price_changed: %v", err)
	}
	if count(t, pool, `SELECT count(*) FROM orders`) != 0 || count(t, pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 10 ||
		count(t, pool, `SELECT count(*) FROM voucher_redemptions`) != 0 {
		t.Error("tidak boleh ada yang tersimpan")
	}
	in.ExpectedTotal = &changed.Total
	if _, err := late.Checkout(ctx, in); err != nil {
		t.Fatalf("total baru diterima: %v", err)
	}
}
