package httpapi

import (
	"context"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/testutil"
)

const bannerHero = `{"slot":"hero","title":" Judul ","imageUrl":"https://images.unsplash.com/photo-1?w=9&h=9","buttonLabel":"Belanja","linkUrl":"/products?category=kaos","sortOrder":2}`

func TestBannerCRUD(t *testing.T) {
	h, pool := newAPI(t)
	rec := do(h, "POST", "/api/admin/banners", "admin", bannerHero)
	got := decodeMap(t, rec)
	if rec.Code != 201 || got["title"] != "Judul" || got["isActive"] != true || got["product"] != nil {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	id := itoa(int64(got["id"].(float64)))

	product := testutil.MakeProduct(t, pool, 0)
	testutil.MakeVariant(t, pool, testutil.VariantOpts{ProductID: product, Size: "m", Color: "black", Price: 99000})
	testutil.MakeVariant(t, pool, testutil.VariantOpts{ProductID: product, Size: "l", Color: "black", Price: 119000})
	body := `{"slot":"complement","title":"Topi","imageUrl":"https://a.b/c.jpg","productId":` + itoa(product) + `,"isActive":false}`
	rec = do(h, "PUT", "/api/admin/banners/"+id, "admin", body)
	got = decodeMap(t, rec)
	p, _ := got["product"].(map[string]any)
	if rec.Code != 200 || got["slot"] != "complement" || got["isActive"] != false || p["minPrice"] != float64(99000) || p["maxPrice"] != float64(119000) {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}

	// Nonaktif: hilang dari publik, tetap ada di admin.
	if page := decodeMap(t, do(h, "GET", "/api/banners", "", "")); page["total"] != float64(0) {
		t.Errorf("banner nonaktif tampil di publik: %v", page)
	}
	if page := decodeMap(t, do(h, "GET", "/api/admin/banners", "admin", "")); page["total"] != float64(1) {
		t.Errorf("daftar admin: %v", page)
	}

	// Produk dihapus: banner tetap ada tanpa produk.
	if _, err := pool.Exec(context.Background(), `DELETE FROM products WHERE id=$1`, product); err != nil {
		t.Fatal(err)
	}
	if got := decodeMap(t, do(h, "GET", "/api/admin/banners/"+id, "admin", "")); got["product"] != nil || got["title"] != "Topi" {
		t.Errorf("setelah produk dihapus: %v", got)
	}

	if rec := do(h, "DELETE", "/api/admin/banners/"+id, "admin", ""); rec.Code != 204 {
		t.Errorf("delete: %d", rec.Code)
	}
	for _, m := range []string{"GET", "DELETE"} {
		if rec := do(h, m, "/api/admin/banners/"+id, "admin", ""); rec.Code != 404 {
			t.Errorf("%s setelah hapus: %d", m, rec.Code)
		}
	}
	if rec := do(h, "PUT", "/api/admin/banners/"+id, "admin", bannerHero); rec.Code != 404 {
		t.Errorf("PUT setelah hapus: %d", rec.Code)
	}
}

func TestBannerUrutan(t *testing.T) {
	h, _ := newAPI(t)
	for _, b := range []string{`"title":"B","sortOrder":2`, `"title":"A","sortOrder":1`} {
		if rec := do(h, "POST", "/api/admin/banners", "admin", `{"slot":"info",`+b+`}`); rec.Code != 201 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
	}
	items := decodeMap(t, do(h, "GET", "/api/banners", "", ""))["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["title"] != "A" {
		t.Fatalf("urutan salah: %v", items)
	}
}

func TestBannerValidasi(t *testing.T) {
	h, _ := newAPI(t)
	hero := func(old, new string) string { return strings.Replace(bannerHero, old, new, 1) }
	for name, body := range map[string]string{
		"slot asing":          hero(`"hero"`, `"lain"`),
		"tanpa judul":         hero(`" Judul "`, `"  "`),
		"judul panjang":       hero(`Judul`, strings.Repeat("a", 81)),
		"tanpa gambar":        `{"slot":"hero","title":"x"}`,
		"gambar http":         hero("https://images", "http://images"),
		"gambar javascript":   hero("https://images.unsplash.com/photo-1?w=9&h=9", "javascript:alert(1)"),
		"tautan javascript":   hero("/products?category=kaos", "javascript:alert(1)"),
		"tautan //":           hero("/products?category=kaos", "//jahat.example"),
		"tautan garis miring": hero("/products?category=kaos", `/\\jahat.example`),
		"tautan http":         hero("/products?category=kaos", "http://a.b"),
		"tombol tanpa tautan": hero("/products?category=kaos", ""),
		"urutan negatif":      hero(`"sortOrder":2`, `"sortOrder":-1`),
		"produk tidak ada":    hero(`"sortOrder":2`, `"productId":999`),
	} {
		if rec := do(h, "POST", "/api/admin/banners", "admin", body); rec.Code != 400 || errCode(t, rec) != "validation_error" {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}

func TestBannerAkses(t *testing.T) {
	h, _ := newAPI(t)
	for _, r := range [][2]string{{"GET", ""}, {"POST", ""}, {"GET", "/1"}, {"PUT", "/1"}, {"DELETE", "/1"}} {
		for token, want := range map[string]int{"": 401, "user": 403} {
			if rec := do(h, r[0], "/api/admin/banners"+r[1], token, bannerHero); rec.Code != want {
				t.Errorf("%s %s token %q: %d, harus %d", r[0], r[1], token, rec.Code, want)
			}
		}
	}
}
