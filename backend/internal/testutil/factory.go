package testutil

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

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
