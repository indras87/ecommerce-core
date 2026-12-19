package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/testutil"
)

const kaosBody = `{"name":"Kaos Polos","shortDescription":"Kaos katun nyaman","description":"Kaos katun 30s","categorySlug":"kaos","weightGrams":200,
"images":{"black":"https://res.cloudinary.com/demo/image/upload/a.jpg"},
"variants":[{"sku":"KP-M-BLK","size":"m","color":"black","price":99000,"stock":20},{"sku":"KP-XL-BLK","size":"xl","color":"black","price":119000,"stock":10}]}`

func decodeMap(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("bukan JSON: %q", rec.Body.String())
	}
	return m
}

func TestCreateProductWithVariants(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")

	rec := do(h, "POST", "/api/admin/products", "admin", kaosBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("buat: %d %q", rec.Code, rec.Body.String())
	}
	created := decodeMap(t, rec)
	if created["slug"] != "kaos-polos" || created["minPrice"] != float64(99000) || created["maxPrice"] != float64(119000) {
		t.Fatalf("respons buat: %v", created)
	}

	id := itoa(int64(created["id"].(float64)))
	rec = do(h, "GET", "/api/admin/products/"+id, "admin", "")
	if rec.Code != 200 {
		t.Fatalf("detail: %d %q", rec.Code, rec.Body.String())
	}
	detail := decodeMap(t, rec)
	vs := detail["variants"].([]any)
	if len(vs) != 2 || vs[0].(map[string]any)["price"] != float64(99000) || vs[1].(map[string]any)["price"] != float64(119000) {
		t.Fatalf("varian detail: %v", vs)
	}

	var initial int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM inventory_movements WHERE reason = 'initial' AND stock_after = delta`).Scan(&initial); err != nil {
		t.Fatal(err)
	}
	if initial != 2 {
		t.Fatalf("movement initial: %d, want 2", initial)
	}
}

func TestCreateProductDuplicateSKU(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	testutil.MakeVariant(t, pool, testutil.VariantOpts{SKU: "KP-M-BLK"})

	rec := do(h, "POST", "/api/admin/products", "admin", kaosBody)
	if rec.Code != 409 || errCode(t, rec) != "sku_taken" {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
}

func TestCreateProductRequiresAdmin(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	if rec := do(h, "POST", "/api/admin/products", "", kaosBody); rec.Code != 401 {
		t.Errorf("tanpa token: %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/admin/products", "user", kaosBody); rec.Code != 403 {
		t.Errorf("user biasa: %d", rec.Code)
	}
	if rec := do(h, "GET", "/api/admin/products", "user", ""); rec.Code != 403 {
		t.Errorf("daftar oleh user biasa: %d", rec.Code)
	}
}

func TestCreateProductRejectsInvalidInput(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")

	noImage := strings.Replace(kaosBody, `"images":{"black":"https://res.cloudinary.com/demo/image/upload/a.jpg"}`, `"images":{}`, 1)
	if rec := do(h, "POST", "/api/admin/products", "admin", noImage); rec.Code != 422 || errCode(t, rec) != "image_required" {
		t.Errorf("tanpa gambar: %d %q", rec.Code, rec.Body.String())
	}
	badSize := strings.Replace(kaosBody, `"size":"xl"`, `"size":"xxxl"`, 1)
	if rec := do(h, "POST", "/api/admin/products", "admin", badSize); rec.Code != 400 || errCode(t, rec) != "validation_error" {
		t.Errorf("ukuran salah: %d %q", rec.Code, rec.Body.String())
	}
	dupCombo := strings.Replace(kaosBody, `"size":"xl"`, `"size":"m"`, 1)
	if rec := do(h, "POST", "/api/admin/products", "admin", dupCombo); rec.Code != 400 {
		t.Errorf("kombinasi ganda: %d %q", rec.Code, rec.Body.String())
	}
	unknownCat := strings.Replace(kaosBody, `"categorySlug":"kaos"`, `"categorySlug":"tidak-ada"`, 1)
	if rec := do(h, "POST", "/api/admin/products", "admin", unknownCat); rec.Code != 400 {
		t.Errorf("kategori tidak ada: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "POST", "/api/admin/products", "admin", `{"name":"x","stock":1}`); rec.Code != 400 || errCode(t, rec) != "invalid_json" {
		t.Errorf("field tak dikenal: %d %q", rec.Code, rec.Body.String())
	}
}

func TestAdminProductsListIncludesProductWithoutVariants(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	testutil.MakeProduct(t, pool, 0)
	if rec := do(h, "POST", "/api/admin/products", "admin", kaosBody); rec.Code != 201 {
		t.Fatalf("buat: %d %q", rec.Code, rec.Body.String())
	}

	rec := do(h, "GET", "/api/admin/products?limit=10", "admin", "")
	if rec.Code != 200 {
		t.Fatalf("daftar: %d %q", rec.Code, rec.Body.String())
	}
	var page struct {
		Items []struct {
			Name         string `json:"name"`
			MinPrice     *int64 `json:"minPrice"`
			VariantCount int    `json:"variantCount"`
			TotalStock   int    `json:"totalStock"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("total %d items %d", page.Total, len(page.Items))
	}
	var kosong, kaos bool
	for _, it := range page.Items {
		switch it.Name {
		case "Kaos Polos":
			kaos = it.VariantCount == 2 && it.TotalStock == 30 && it.MinPrice != nil && *it.MinPrice == 99000
		default:
			kosong = it.VariantCount == 0 && it.MinPrice == nil
		}
	}
	if !kosong || !kaos {
		t.Fatalf("isi daftar salah: %q", rec.Body.String())
	}

	rec = do(h, "GET", "/api/admin/products?search=polos&category=kaos", "admin", "")
	if page := decodeMap(t, rec); page["total"] != float64(1) {
		t.Fatalf("filter: %q", rec.Body.String())
	}
	if rec := do(h, "GET", "/api/admin/products/9999", "admin", ""); rec.Code != 404 {
		t.Errorf("detail tak ada: %d", rec.Code)
	}
}
