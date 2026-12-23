package main

import (
	"context"
	"testing"

	"ecommerce-core/backend/internal/testutil"
)

func TestSeedIdempotent(t *testing.T) {
	pool := testutil.NewDB(t)
	ctx := context.Background()
	count := func(q string) int {
		var n int
		if err := pool.QueryRow(ctx, q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if err := seed(ctx, pool); err != nil {
		t.Fatal(err)
	}
	q := "SELECT (SELECT count(*) FROM categories)+(SELECT count(*) FROM products)+(SELECT count(*) FROM product_variants)+(SELECT count(*) FROM vouchers)+(SELECT count(*) FROM inventory_movements)"
	first := count(q)
	if err := seed(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if second := count(q); second != first {
		t.Fatalf("seed tidak idempotent: %d != %d", first, second)
	}
	if count("SELECT count(*) FROM products WHERE (SELECT min(price)<max(price) FROM product_variants v WHERE v.product_id=products.id)") < 1 {
		t.Error("butuh produk dengan harga varian berbeda")
	}
	if count("SELECT count(*) FROM product_variants WHERE stock=0") < 1 || count("SELECT count(*) FROM product_variants WHERE stock=1") < 1 {
		t.Error("butuh varian stok 0 dan stok 1")
	}
	if count("SELECT count(*) FROM vouchers") != 3 {
		t.Error("butuh 3 voucher")
	}
	if count("SELECT count(*) FROM products") < 6 {
		t.Error("butuh minimal 6 produk")
	}
}
