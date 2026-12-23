package seed

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/testutil"
)

const allRows = `SELECT (SELECT count(*) FROM categories)+(SELECT count(*) FROM products)+(SELECT count(*) FROM product_variants)
	+(SELECT count(*) FROM vouchers)+(SELECT count(*) FROM inventory_movements)+(SELECT count(*) FROM banners)`

func scan[T any](t *testing.T, pool *pgxpool.Pool, q string) T {
	t.Helper()
	var v T
	if err := pool.QueryRow(context.Background(), q).Scan(&v); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return v
}

func run(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if err := Run(context.Background(), pool); err != nil {
		t.Fatal(err)
	}
}

func TestSeedIdempotent(t *testing.T) {
	pool := testutil.NewDB(t)
	run(t, pool)
	first := scan[int](t, pool, allRows)
	run(t, pool)
	if second := scan[int](t, pool, allRows); second != first {
		t.Fatalf("seed tidak idempotent: %d != %d", first, second)
	}
	for q, min := range map[string]int{
		"SELECT count(*) FROM products WHERE (SELECT min(price)<max(price) FROM product_variants v WHERE v.product_id=products.id)": 1,
		"SELECT count(*) FROM product_variants WHERE stock=0":                                                                       1,
		"SELECT count(*) FROM product_variants WHERE stock=1":                                                                       1,
		"SELECT count(*) FROM vouchers":                                                                                             3,
		"SELECT count(*) FROM products":                                                                                             6,
		"SELECT count(DISTINCT slot) FROM banners":                                                                                  10,
		"SELECT count(*) FROM banners WHERE product_id > 0":                                                                         5,
	} {
		if n := scan[int](t, pool, q); n < min {
			t.Errorf("%s = %d, butuh minimal %d", q, n, min)
		}
	}
}

func TestSetiapWarnaPunyaFoto(t *testing.T) {
	used := map[string]bool{}
	for _, p := range products() {
		for _, v := range p.variants {
			key := p.slug + "/" + v.color
			used[key] = true
			if photos[key] == "" {
				t.Errorf("%s belum punya foto", key)
			}
			if u := productPhoto(p.slug, v.color); !strings.HasPrefix(u, "https://images.unsplash.com/photo-") || strings.Count(u, "?") != 1 {
				t.Errorf("URL %s salah: %s", key, u)
			}
		}
	}
	if len(used) != len(photos) {
		t.Errorf("ada foto yang tidak dipakai: %d foto, %d warna", len(photos), len(used))
	}
}

// Database lama: gambar sementara dan kosong diisi, foto unggahan admin tetap.
func TestSeedMengisiFotoKosongSaja(t *testing.T) {
	pool := testutil.NewDB(t)
	cat := testutil.MakeCategory(t, pool, "aksesoris")
	const admin = "https://res.cloudinary.com/demo/image/upload/topi.jpg"
	for slug, images := range map[string]string{
		"topi-baseball": `{"black":"` + admin + `","blue":"https://placehold.co/600x600?text=x"}`,
		"kaos-polos":    `{"white":""}`,
	} {
		if _, err := pool.Exec(context.Background(), `INSERT INTO products(name, slug, short_description, description, category_id, weight_grams, images)
			VALUES ($1,$1,'x','x',$2,100,$3)`, slug, cat, images); err != nil {
			t.Fatal(err)
		}
	}
	run(t, pool)
	img := func(slug, color string) string {
		return scan[string](t, pool, `SELECT images->>'`+color+`' FROM products WHERE slug='`+slug+`'`)
	}
	if got := img("topi-baseball", "black"); got != admin {
		t.Errorf("foto admin tertimpa: %s", got)
	}
	for _, k := range [][2]string{{"topi-baseball", "blue"}, {"kaos-polos", "white"}, {"kaos-polos", "black"}} {
		if got := img(k[0], k[1]); got != productPhoto(k[0], k[1]) {
			t.Errorf("%v tidak terisi: %s", k, got)
		}
	}
}

func TestSeedTidakMembuatUlangYangDihapus(t *testing.T) {
	pool := testutil.NewDB(t)
	run(t, pool)
	if _, err := pool.Exec(context.Background(), `DELETE FROM banners; DELETE FROM products WHERE slug='kaos-polos'`); err != nil {
		t.Fatal(err)
	}
	run(t, pool)
	if n := scan[int](t, pool, `SELECT (SELECT count(*) FROM banners)+(SELECT count(*) FROM products WHERE slug='kaos-polos')`); n != 0 {
		t.Fatalf("%d data yang dihapus muncul lagi", n)
	}
}

func TestSeedBersamaan(t *testing.T) {
	pool := testutil.NewDB(t)
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Go(func() { errs[i] = Run(context.Background(), pool) })
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM banners`); n != 18 {
		t.Fatalf("banner %d, harus 18", n)
	}
}
