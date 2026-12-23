package httpapi

import (
	"fmt"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/testutil"
)

func photosJSON(n int) string {
	list := make([]string, n)
	for i := range list {
		list[i] = fmt.Sprintf(`"https://res.cloudinary.com/demo/image/upload/%d.jpg"`, i)
	}
	return `"photos":[` + strings.Join(list, ",") + `]`
}

func TestProductPhotos(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	with := func(photos string) string { return strings.Replace(kaosBody, `"images":`, photos+`,"images":`, 1) }

	rec := do(h, "POST", "/api/admin/products", "admin", with(photosJSON(10)))
	got := decodeMap(t, rec)
	if rec.Code != 201 || len(got["photos"].([]any)) != 10 {
		t.Fatalf("10 foto: %d %s", rec.Code, rec.Body)
	}
	id := itoa(int64(got["id"].(float64)))
	first := func() (string, int) {
		p := decodeMap(t, do(h, "GET", "/api/products/"+id, "", ""))["photos"].([]any)
		if len(p) == 0 {
			return "", 0
		}
		return p[0].(string), len(p)
	}
	if u, n := first(); n != 10 || !strings.HasSuffix(u, "/0.jpg") {
		t.Errorf("detail publik: %s %d", u, n)
	}

	base := `{"name":"Kaos Polos","shortDescription":"Kaos","description":"Kaos","categorySlug":"kaos","weightGrams":200,"images":{"black":"https://a.b/c.jpg","white":"https://a.b/d.jpg"}`
	// Tanpa field photos: galeri lama dipertahankan.
	if rec := do(h, "PUT", "/api/admin/products/"+id, "admin", base+"}"); rec.Code != 200 {
		t.Fatalf("PUT tanpa photos: %d %s", rec.Code, rec.Body)
	}
	if _, n := first(); n != 10 {
		t.Errorf("galeri hilang saat PUT tanpa photos: %d", n)
	}
	// Urutan baru disimpan apa adanya; array kosong mengosongkan galeri.
	do(h, "PUT", "/api/admin/products/"+id, "admin", base+`,"photos":["https://a.b/z.jpg","https://a.b/a.jpg"]}`)
	if u, n := first(); n != 2 || u != "https://a.b/z.jpg" {
		t.Errorf("urutan: %s %d", u, n)
	}
	do(h, "PUT", "/api/admin/products/"+id, "admin", base+`,"photos":[]}`)
	if _, n := first(); n != 0 {
		t.Errorf("galeri tidak kosong: %d", n)
	}

	for name, photos := range map[string]string{
		"11 foto": photosJSON(11),
		"http":    `"photos":["http://a.b/c.jpg"]`,
		"ganda":   `"photos":["https://a.b/c.jpg","https://a.b/c.jpg"]`,
	} {
		if rec := do(h, "POST", "/api/admin/products", "admin", with(photos)); rec.Code != 400 || errCode(t, rec) != "validation_error" {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	// Produk tanpa photos: array kosong, bukan null.
	rec = do(h, "POST", "/api/admin/products", "admin", strings.NewReplacer("KP-", "KQ-", "kp-", "kq-").Replace(kaosBody))
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"photos":[]`) {
		t.Errorf("photos bukan []: %d %s", rec.Code, rec.Body)
	}
}
