package httpapi

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"ecommerce-core/backend/internal/testutil"
)

func TestSalePriceEverywhere(t *testing.T) {
	h, pool := newAPI(t)
	p := testutil.MakeProduct(t, pool, 0)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{ProductID: p, Price: 119000, Stock: 5})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "SEPULUH"})
	id := itoa(p)
	sale := func(start, end time.Time) string {
		return `{"percent":20,"startsAt":"` + start.UTC().Format(time.RFC3339) + `","endsAt":"` + end.UTC().Format(time.RFC3339) + `"}`
	}
	if _, err := pool.Exec(t.Context(), `UPDATE products SET sale_percent=20, sale_starts_at=now()-interval '1 hour', sale_ends_at=now()+interval '1 hour' WHERE id=$1`, p); err != nil {
		t.Fatal(err)
	}
	items := decodeMap(t, do(h, "GET", "/api/products?sale=1", "", ""))["items"].([]any)
	it := items[0].(map[string]any)
	if len(items) != 1 || it["minPrice"] != float64(95200) || it["compareAtMin"] != float64(119000) || it["sale"].(map[string]any)["percent"] != float64(20) {
		t.Errorf("daftar: %v", it)
	}
	d := decodeMap(t, do(h, "GET", "/api/products/"+id, "", ""))
	dv := d["variants"].([]any)[0].(map[string]any)
	if dv["price"] != float64(95200) || dv["compareAtPrice"] != float64(119000) || d["minPrice"] != float64(95200) {
		t.Errorf("detail: %v", dv)
	}
	cart := do(h, "POST", "/api/cart/validate", "", `{"items":[{"variantId":`+itoa(v)+`,"quantity":1}]}`).Body.String()
	if !strings.Contains(cart, `"price":95200`) {
		t.Errorf("keranjang: %s", cart)
	}
	chk := decodeMap(t, do(h, "POST", "/api/vouchers/check", "user", `{"code":"SEPULUH","items":[{"variantId":`+itoa(v)+`,"quantity":2}],"shippingCost":0}`))
	if chk["subtotal"] != float64(190400) || chk["itemDiscount"] != float64(19040) {
		t.Errorf("voucher: %v", chk)
	}
	if admin := decodeMap(t, do(h, "GET", "/api/admin/products/"+id, "admin", "")); admin["variants"].([]any)[0].(map[string]any)["price"] != float64(119000) || admin["sale"] == nil {
		t.Errorf("admin harus melihat harga dasar: %v", admin)
	}

	// Ubah lewat admin: tidak dikirim = tetap; null = dihapus; belum mulai = tidak tampil di publik.
	body := strings.Replace(bodyProduct, `"categorySlug":"kaos"`, `"categorySlug":"`+one[string](t, pool, `SELECT c.slug FROM categories c JOIN products p ON p.category_id=c.id WHERE p.id=$1`, p)+`"`, 1)
	put := func(extra string) int {
		return do(h, "PUT", "/api/admin/products/"+id, "admin", strings.TrimSuffix(body, "}")+extra+"}").Code
	}
	if c := put(``); c != http.StatusOK && c != http.StatusUnprocessableEntity {
		t.Fatal(c)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE product_variants SET color='black' WHERE product_id=$1`, p); err != nil {
		t.Fatal(err)
	}
	if put(``) != 200 || one[int](t, pool, `SELECT sale_percent::int FROM products WHERE id=$1`, p) != 20 {
		t.Error("promo harus tetap")
	}
	now := time.Now()
	if put(`,"sale":`+sale(now.Add(time.Hour), now.Add(2*time.Hour))) != 200 {
		t.Error("atur promo")
	}
	if d := decodeMap(t, do(h, "GET", "/api/products/"+id, "", "")); d["sale"] != nil || d["minPrice"] != float64(119000) {
		t.Errorf("promo belum mulai: %v", d["sale"])
	}
	if put(`,"sale":null`) != 200 || one[bool](t, pool, `SELECT sale_percent IS NOT NULL FROM products WHERE id=$1`, p) {
		t.Error("promo harus terhapus")
	}
}

func TestSaleValidation(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	createKaos(t, h)
	for _, bad := range []string{
		`{"percent":0,"startsAt":"2030-01-01T00:00:00Z","endsAt":"2030-02-01T00:00:00Z"}`,
		`{"percent":91,"startsAt":"2030-01-01T00:00:00Z","endsAt":"2030-02-01T00:00:00Z"}`,
		`{"percent":10,"startsAt":"2030-02-01T00:00:00Z","endsAt":"2030-01-01T00:00:00Z"}`,
		`{"percent":10,"startsAt":"2030-01-01T00:00:00Z"}`,
		`{"percent":10,"x":1}`,
	} {
		body := strings.TrimSuffix(bodyProduct, "}") + `,"sale":` + bad + `}`
		if rec := do(h, "PUT", "/api/admin/products/1", "admin", body); rec.Code != 400 {
			t.Errorf("%s: %d %s", bad, rec.Code, rec.Body.String())
		}
	}
}
