package seed

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	catalogrules "ecommerce-core/backend/internal/catalog"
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
		"SELECT count(*) FROM products":                                                                                             20,
		"SELECT count(*) FROM (SELECT 1 FROM products GROUP BY category_id HAVING count(*) = 5) x":                                  4,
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
	for _, p := range append(products(), moreProducts()...) {
		seen := map[string]bool{}
		for _, u := range galleryPhotos(p.slug) {
			seen[u] = true
		}
		for _, v := range p.variants {
			seen[productPhoto(p.slug, v.color)] = true
			if !slices.Contains(catalogrules.Sizes, v.size) || !slices.Contains(catalogrules.Colors, v.color) {
				t.Errorf("%s: varian %s/%s tidak bisa disimpan lewat admin", p.slug, v.size, v.color)
			}
		}
		if len(seen) != 5 {
			t.Errorf("%s punya %d foto, harus 5", p.slug, len(seen))
		}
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

// Database yang sudah menjalankan paket pertama: produk baru masuk, galeri dari admin tetap.
func TestSeedMelengkapiDatabaseLama(t *testing.T) {
	pool := testutil.NewDB(t)
	run(t, pool)
	if _, err := pool.Exec(context.Background(), `DELETE FROM seed_runs WHERE name='catalog-v2'; DELETE FROM products WHERE slug='sepatu-lari';
		UPDATE products SET photos='[]' WHERE slug='kaos-polos'; UPDATE products SET photos='["https://a.b/admin.jpg"]' WHERE slug='kaos-grafis'`); err != nil {
		t.Fatal(err)
	}
	run(t, pool)
	for q, want := range map[string]string{
		"SELECT count(*)::text FROM products":                                           "20",
		"SELECT jsonb_array_length(photos)::text FROM products WHERE slug='kaos-polos'": "3",
		"SELECT photos->>0 FROM products WHERE slug='kaos-grafis'":                      "https://a.b/admin.jpg",
	} {
		if got := scan[string](t, pool, q); got != want {
			t.Errorf("%s = %s, harus %s", q, got, want)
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

// Kategori contoh yang sudah dihapus admin tidak boleh menggagalkan seed; produknya dilewati.
func TestSeedKategoriDihapusAdmin(t *testing.T) {
	pool := testutil.NewDB(t)
	if _, err := pool.Exec(context.Background(), `INSERT INTO seed_runs(name) VALUES ('catalog-v1'), ('banners-v1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), `INSERT INTO categories(name, slug) VALUES ('Kaos','kaos'), ('Celana','celana'), ('Sepatu','sepatu')`); err != nil {
		t.Fatal(err)
	}
	run(t, pool)
	if n := scan[int](t, pool, `SELECT count(*) FROM products`); n == 0 {
		t.Error("produk kategori lain harus tetap dibuat")
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM categories`); n != 3 {
		t.Errorf("kategori yang dihapus muncul lagi: %d", n)
	}
}

// Admin menghapus produk contoh sebelum paket banner jalan: banner tetap dibuat dan menuju katalog.
func TestSeedBannerTanpaProduk(t *testing.T) {
	pool := testutil.NewDB(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO seed_runs(name) VALUES ('catalog-v1')`); err != nil {
		t.Fatal(err)
	}
	run(t, pool)
	if n := scan[int](t, pool, `SELECT count(*) FROM banners WHERE slot='gallery' AND link_url='/products' AND product_id IS NULL`); n == 0 {
		t.Fatal("banner galeri tanpa produk harus menuju /products")
	}
}

func TestSeedGagalTidakSetengahJalan(t *testing.T) {
	pool := testutil.NewDB(t)
	total := func() int {
		return scan[int](t, pool, `SELECT (SELECT count(*) FROM products)+(SELECT count(*) FROM banners)+(SELECT count(*) FROM seed_runs)`)
	}
	if _, err := pool.Exec(context.Background(), `ALTER TABLE vouchers ADD CONSTRAINT uji_gagal CHECK (false)`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `ALTER TABLE vouchers DROP CONSTRAINT IF EXISTS uji_gagal`)
	})
	if err := Run(context.Background(), pool); err == nil || total() != 0 {
		t.Fatalf("seed gagal harus error tanpa sisa data: %v, sisa %d", err, total())
	}
	if _, err := pool.Exec(context.Background(), `ALTER TABLE vouchers DROP CONSTRAINT uji_gagal`); err != nil {
		t.Fatal(err)
	}
	run(t, pool)
	if total() == 0 {
		t.Fatal("seed harus bisa diulang")
	}
}
