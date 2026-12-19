package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/testutil"
)

// makeProductWithPrices menyisipkan produk langsung di database dengan satu varian per harga.
func makeProductWithPrices(t *testing.T, pool *pgxpool.Pool, name string, categoryID int64, prices ...int64) int64 {
	t.Helper()
	var pid int64
	err := pool.QueryRow(context.Background(), `INSERT INTO products (name, slug, short_description, description, category_id, weight_grams)
		VALUES ($1, $2, 'Produk uji', 'Deskripsi produk uji', $3, 200) RETURNING id`, name, name+"-slug", categoryID).Scan(&pid)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range prices {
		testutil.MakeVariant(t, pool, testutil.VariantOpts{ProductID: pid, Size: []string{"s", "m", "l", "xl"}[i], Price: p})
	}
	return pid
}

type publicPage struct {
	Items []struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		MinPrice int64  `json:"minPrice"`
		MaxPrice int64  `json:"maxPrice"`
	} `json:"items"`
	Total int64 `json:"total"`
}

func listPublic(t *testing.T, h http.Handler, query string) (publicPage, int) {
	t.Helper()
	rec := do(h, "GET", "/api/products?"+query, "", "")
	var page publicPage
	if rec.Code == 200 {
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
			t.Fatalf("%q: %v", query, err)
		}
	}
	return page, rec.Code
}

func TestPublicHidesProductsWithoutVariants(t *testing.T) {
	h, pool := newAPI(t)
	cat := testutil.MakeCategory(t, pool, "kaos")
	empty := testutil.MakeProduct(t, pool, cat)
	createKaos(t, h)

	page, code := listPublic(t, h, "")
	if code != 200 || page.Total != 1 || len(page.Items) != 1 || page.Items[0].Name != "Kaos Polos" {
		t.Fatalf("daftar: %d %+v", code, page)
	}
	if rec := do(h, "GET", "/api/products/"+itoa(empty), "", ""); rec.Code != 404 {
		t.Errorf("detail produk tanpa varian: %d", rec.Code)
	}
}

func TestPublicListPriceRange(t *testing.T) {
	h, pool := newAPI(t)
	cat := testutil.MakeCategory(t, pool, "kaos")
	pid := makeProductWithPrices(t, pool, "Jaket", cat, 50000, 70000, 60000)

	rec := do(h, "GET", "/api/products/"+itoa(pid), "", "")
	if rec.Code != 200 {
		t.Fatalf("detail: %d %q", rec.Code, rec.Body.String())
	}
	d := decodeMap(t, rec)
	if d["minPrice"] != float64(50000) || d["maxPrice"] != float64(70000) || len(d["variants"].([]any)) != 3 {
		t.Fatalf("detail: %q", rec.Body.String())
	}
	page, _ := listPublic(t, h, "")
	if page.Total != 1 || page.Items[0].MinPrice != 50000 || page.Items[0].MaxPrice != 70000 {
		t.Fatalf("daftar: %+v", page)
	}
}

func TestPublicListSortByMinPrice(t *testing.T) {
	h, pool := newAPI(t)
	cat := testutil.MakeCategory(t, pool, "kaos")
	a := makeProductWithPrices(t, pool, "A", cat, 90000)
	b := makeProductWithPrices(t, pool, "B", cat, 30000, 200000)
	c := makeProductWithPrices(t, pool, "C", cat, 60000)
	_, _ = a, c

	want := func(query string, ids ...int64) {
		t.Helper()
		page, code := listPublic(t, h, query)
		if code != 200 || len(page.Items) != len(ids) {
			t.Fatalf("%s: %d %+v", query, code, page)
		}
		for i, id := range ids {
			if page.Items[i].ID != id {
				t.Errorf("%s: posisi %d = %d, want %d", query, i, page.Items[i].ID, id)
			}
		}
	}
	want("sort=price_asc", b, c, a)
	want("sort=price_desc", a, c, b)
	want("sort=newest", c, b, a)
	want("sort=oldest", a, b, c)
	if _, code := listPublic(t, h, "sort=termurah"); code != 400 {
		t.Errorf("sort tidak valid: %d", code)
	}
}

func TestPublicFiltersAndSearch(t *testing.T) {
	h, pool := newAPI(t)
	kaos := testutil.MakeCategory(t, pool, "kaos")
	topi := testutil.MakeCategory(t, pool, "topi")
	makeProductWithPrices(t, pool, "Kaos Hitam", kaos, 99000)
	makeProductWithPrices(t, pool, "Topi Baseball", topi, 45000)
	makeProductWithPrices(t, pool, "Kaos 100 Persen", kaos, 10000)

	if page, _ := listPublic(t, h, "category=topi"); page.Total != 1 || page.Items[0].Name != "Topi Baseball" {
		t.Errorf("filter kategori: %+v", page)
	}
	if page, _ := listPublic(t, h, "search=KAOS%20HITAM"); page.Total != 1 {
		t.Errorf("pencarian tidak peka huruf: %+v", page)
	}
	if page, _ := listPublic(t, h, "search=100%25"); page.Total != 0 {
		t.Errorf("persen dianggap wildcard: %+v", page)
	}
	if page, _ := listPublic(t, h, "search=100"); page.Total != 1 || page.Items[0].Name != "Kaos 100 Persen" {
		t.Errorf("pencarian angka: %+v", page)
	}
	if page, _ := listPublic(t, h, "search=zzz"); page.Total != 0 || page.Items == nil {
		t.Errorf("tanpa hasil harus items []: %+v", page)
	}
}

func TestPublicPaginationAndLimits(t *testing.T) {
	h, pool := newAPI(t)
	cat := testutil.MakeCategory(t, pool, "kaos")
	for i := 0; i < 5; i++ {
		makeProductWithPrices(t, pool, "Produk "+itoa(int64(i)), cat, 1000)
	}
	page, code := listPublic(t, h, "limit=2&offset=2")
	if code != 200 || page.Total != 5 || len(page.Items) != 2 {
		t.Fatalf("pagination: %d %+v", code, page)
	}
	if _, code := listPublic(t, h, "limit=101"); code != 400 {
		t.Errorf("limit 101: %d", code)
	}
}
