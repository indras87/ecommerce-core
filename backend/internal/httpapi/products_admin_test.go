package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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

// createKaos membuat produk kaosBody dan mengembalikan id produk serta id varian (urut: M, XL).
func createKaos(t *testing.T, h http.Handler) (int64, []int64) {
	t.Helper()
	rec := do(h, "POST", "/api/admin/products", "admin", kaosBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("buat: %d %q", rec.Code, rec.Body.String())
	}
	d := decodeMap(t, rec)
	var vids []int64
	for _, v := range d["variants"].([]any) {
		vids = append(vids, int64(v.(map[string]any)["id"].(float64)))
	}
	return int64(d["id"].(float64)), vids
}

func TestUpdateVariantPriceChangesMinPrice(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	pid, vids := createKaos(t, h)

	rec := do(h, "PUT", "/api/admin/variants/"+itoa(vids[0]), "admin", `{"sku":"KP-M-BLK","price":105000}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"price":105000`) {
		t.Fatalf("ubah harga: %d %q", rec.Code, rec.Body.String())
	}
	rec = do(h, "GET", "/api/admin/products/"+itoa(pid), "admin", "")
	if d := decodeMap(t, rec); d["minPrice"] != float64(105000) || d["maxPrice"] != float64(119000) {
		t.Fatalf("minPrice tidak ikut berubah: %q", rec.Body.String())
	}
	if rec := do(h, "PUT", "/api/admin/variants/"+itoa(vids[0]), "admin", `{"sku":"KP-M-BLK","price":105000,"stock":5}`); rec.Code != 400 {
		t.Errorf("stok di body harus ditolak: %d", rec.Code)
	}
	if rec := do(h, "PUT", "/api/admin/variants/9999", "admin", `{"sku":"X-1","price":1}`); rec.Code != 404 || errCode(t, rec) != "not_found" {
		t.Errorf("varian tak ada: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "PUT", "/api/admin/variants/"+itoa(vids[0]), "admin", `{"sku":"KP-XL-BLK","price":1}`); rec.Code != 409 || errCode(t, rec) != "sku_taken" {
		t.Errorf("sku ganda: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "PUT", "/api/admin/variants/"+itoa(vids[0]), "user", `{}`); rec.Code != 403 {
		t.Errorf("user biasa: %d", rec.Code)
	}
}

func TestDeleteVariantKeepsOrderSnapshot(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	_, vids := createKaos(t, h)
	ctx := context.Background()
	var orderID int64
	err := pool.QueryRow(ctx, `INSERT INTO orders (user_id, customer_email, status, recipient_name, phone, address, district, city,
		province, postal_code, shipping_courier, shipping_service, subtotal, shipping_cost, total)
		VALUES ('u1', 'u@x.id', 'paid', 'Budi Santoso', '081234567890', 'Jl. Merdeka 1', 'Menteng', 'Jakarta Pusat',
		'DKI Jakarta', '10310', 'jne', 'reg', 99000, 10000, 109000) RETURNING id`).Scan(&orderID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO order_items (order_id, variant_id, product_name, sku, size, color, unit_price, quantity)
		VALUES ($1, $2, 'Kaos Polos', 'KP-M-BLK', 'm', 'black', 99000, 1)`, orderID, vids[0]); err != nil {
		t.Fatal(err)
	}

	if rec := do(h, "DELETE", "/api/admin/variants/"+itoa(vids[0]), "admin", ""); rec.Code != 204 {
		t.Fatalf("hapus varian: %d %q", rec.Code, rec.Body.String())
	}
	var variantID *int64
	var sku string
	var price int64
	if err := pool.QueryRow(ctx, `SELECT variant_id, sku, unit_price FROM order_items WHERE order_id = $1`, orderID).Scan(&variantID, &sku, &price); err != nil {
		t.Fatal(err)
	}
	if variantID != nil || sku != "KP-M-BLK" || price != 99000 {
		t.Fatalf("snapshot rusak: variant=%v sku=%q harga=%d", variantID, sku, price)
	}
	if rec := do(h, "DELETE", "/api/admin/variants/"+itoa(vids[0]), "admin", ""); rec.Code != 404 {
		t.Errorf("hapus dua kali: %d", rec.Code)
	}
}

func TestAddVariantDuplicate(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	pid, _ := createKaos(t, h)
	path := "/api/admin/products/" + itoa(pid) + "/variants"

	if rec := do(h, "POST", path, "admin", `{"sku":"KP-L-BLK","size":"l","color":"black","price":99000,"stock":5}`); rec.Code != 201 ||
		!strings.Contains(rec.Body.String(), `"sku":"KP-L-BLK"`) {
		t.Fatalf("tambah: %d %q", rec.Code, rec.Body.String())
	}
	var initial int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM inventory_movements m JOIN product_variants v ON v.id = m.variant_id WHERE v.sku = 'KP-L-BLK' AND m.reason = 'initial'`).Scan(&initial); err != nil || initial != 1 {
		t.Fatalf("movement initial varian baru: %d %v", initial, err)
	}
	if rec := do(h, "POST", path, "admin", `{"sku":"KP-L-BLK2","size":"l","color":"black","price":1,"stock":0}`); rec.Code != 409 || errCode(t, rec) != "variant_exists" {
		t.Errorf("kombinasi ganda: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "POST", path, "admin", `{"sku":"KP-M-BLK","size":"s","color":"black","price":1,"stock":0}`); rec.Code != 409 || errCode(t, rec) != "sku_taken" {
		t.Errorf("sku ganda: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "POST", path, "admin", `{"sku":"KP-S-WHT","size":"s","color":"white","price":1,"stock":0}`); rec.Code != 422 || errCode(t, rec) != "image_required" {
		t.Errorf("warna tanpa gambar: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "POST", "/api/admin/products/9999/variants", "admin", `{"sku":"A-1","size":"s","color":"black","price":1,"stock":0}`); rec.Code != 404 {
		t.Errorf("produk tak ada: %d", rec.Code)
	}
	if rec := do(h, "POST", path, "", `{}`); rec.Code != 401 {
		t.Errorf("tanpa token: %d", rec.Code)
	}
}

func TestUpdateAndDeleteProduct(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	pid, _ := createKaos(t, h)
	path := "/api/admin/products/" + itoa(pid)

	noBlack := `{"name":"Kaos Polos","shortDescription":"Kaos katun nyaman","description":"Kaos katun 30s","categorySlug":"kaos","weightGrams":200,"images":{"white":"https://x.id/w.jpg"}}`
	if rec := do(h, "PUT", path, "admin", noBlack); rec.Code != 422 || errCode(t, rec) != "image_required" {
		t.Errorf("gambar hilang: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "PUT", path, "admin", kaosBody); rec.Code != 400 || errCode(t, rec) != "invalid_json" {
		t.Errorf("variants di PUT harus ditolak: %d %q", rec.Code, rec.Body.String())
	}
	update := `{"name":"Kaos Baru","shortDescription":"Kaos baru","description":"Deskripsi baru","categorySlug":"kaos","weightGrams":250,
		"images":{"black":"https://res.cloudinary.com/demo/image/upload/c.jpg"}}`
	rec := do(h, "PUT", path, "admin", update)
	if rec.Code != 200 {
		t.Fatalf("ubah: %d %q", rec.Code, rec.Body.String())
	}
	if d := decodeMap(t, rec); d["name"] != "Kaos Baru" || d["slug"] != "kaos-polos" || len(d["variants"].([]any)) != 2 {
		t.Fatalf("respons ubah: %q", rec.Body.String())
	}
	if rec := do(h, "PUT", "/api/admin/products/9999", "admin", update); rec.Code != 404 {
		t.Errorf("ubah tak ada: %d", rec.Code)
	}
	if rec := do(h, "DELETE", path, "admin", ""); rec.Code != 204 {
		t.Fatalf("hapus: %d", rec.Code)
	}
	if rec := do(h, "GET", path, "admin", ""); rec.Code != 404 {
		t.Errorf("detail setelah hapus: %d", rec.Code)
	}
	if rec := do(h, "DELETE", path, "admin", ""); rec.Code != 404 {
		t.Errorf("hapus dua kali: %d", rec.Code)
	}
	if rec := do(h, "DELETE", path, "user", ""); rec.Code != 403 {
		t.Errorf("hapus oleh user: %d", rec.Code)
	}
}

// Nama sama dibuat bersamaan: semua berhasil dengan slug berbeda (tanpa 500 karena slug ganda).
func TestCreateProductConcurrentSameNameGetsUniqueSlugs(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	const workers = 8
	slugs := make([]string, workers)
	codes := make([]int, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			body := strings.Replace(kaosBody, `"sku":"KP-M-BLK"`, `"sku":"KP-M-`+itoa(int64(i))+`"`, 1)
			body = strings.Replace(body, `"sku":"KP-XL-BLK"`, `"sku":"KP-XL-`+itoa(int64(i))+`"`, 1)
			rec := do(h, "POST", "/api/admin/products", "admin", body)
			codes[i] = rec.Code
			if rec.Code == http.StatusCreated {
				slugs[i], _ = decodeMap(t, rec)["slug"].(string)
			}
		}()
	}
	close(start)
	wg.Wait()
	seen := map[string]bool{}
	for i := range workers {
		if codes[i] != http.StatusCreated || seen[slugs[i]] {
			t.Fatalf("worker %d: status %d slug %q (sudah dipakai: %v)", i, codes[i], slugs[i], seen[slugs[i]])
		}
		seen[slugs[i]] = true
	}
}
