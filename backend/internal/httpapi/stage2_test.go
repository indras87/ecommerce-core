package httpapi

import (
	"strings"
	"testing"

	"ecommerce-core/backend/internal/testutil"
)

func TestPublicListRating(t *testing.T) {
	e := newReturnsEnv(t)
	id, item1, item2 := e.newOrder(t)
	other, otherItem, _ := e.newOrder(t)
	e.review(t, id, reviewJSON(item1, 5, ""))
	e.review(t, id, reviewJSON(item2, 4, ""))
	e.review(t, other, reviewJSON(otherItem, 1, ""))
	e.exec(t, `UPDATE product_reviews SET product_id=(SELECT min(product_id) FROM product_reviews)`)
	e.exec(t, `UPDATE product_reviews SET hidden_at=now() WHERE rating=1`)
	want := map[float64]bool{}
	for _, it := range decodeMap(t, do(e.h, "GET", "/api/products?limit=100", "", ""))["items"].([]any) {
		r := it.(map[string]any)["rating"].(map[string]any)
		if r["count"] == float64(2) && r["average"] != 4.5 {
			t.Errorf("rating: %v", r)
		}
		want[r["count"].(float64)] = true
	}
	if !want[2] || !want[0] {
		t.Errorf("harus ada produk dengan 2 dan 0 ulasan: %v", want)
	}
}

func TestRecentAddresses(t *testing.T) {
	e := newReturnsEnv(t)
	variant := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 100})
	mk := func(user, street string, ago int) {
		id := testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{UserID: user, Items: []testutil.ItemOpts{{VariantID: variant, Quantity: 1}}})
		e.exec(t, `UPDATE orders SET address=$2, created_at=now()-make_interval(mins=>$3) WHERE id=$1`, id, street, ago)
	}
	user := "u1"
	for i, s := range []string{"Jalan A 1", "Jalan B 2", "Jalan C 3", "Jalan D 4", "Jalan E 5", "Jalan F 6", "jalan a 1"} {
		mk(user, s, i)
	}
	mk("orang-lain", "Jalan Rahasia 9", 0)
	rec := do(e.h, "GET", "/api/addresses", "user", "")
	items := decodeMap(t, rec)["items"].([]any)
	if rec.Code != 200 || len(items) != 5 || items[0].(map[string]any)["address"] != "Jalan A 1" || strings.Contains(rec.Body.String(), "Rahasia") {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestCategorySizeGuide(t *testing.T) {
	h, _ := newAPI(t)
	guide := `Ukuran\tDada\nM\t100`
	rec := do(h, "POST", "/api/admin/categories", "admin", `{"name":"Kaos","slug":"kaos","sizeGuide":"`+guide+`"}`)
	if rec.Code != 201 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	id := itoa(int64(decodeMap(t, rec)["id"].(float64)))
	if rec := do(h, "PUT", "/api/admin/categories/"+id, "admin", `{"name":"Kaos Baru","slug":"kaos"}`); decodeMap(t, rec)["sizeGuide"] != "Ukuran\tDada\nM\t100" {
		t.Errorf("panduan tidak dipertahankan: %s", rec.Body.String())
	}
	for _, bad := range []string{`Ukuran;Dada\nM;100;x`, `Ukuran\nM`, `Ukuran;Dada`} {
		if rec := do(h, "PUT", "/api/admin/categories/"+id, "admin", `{"name":"K","slug":"kaos","sizeGuide":"`+bad+`"}`); rec.Code != 400 {
			t.Errorf("%s: %d", bad, rec.Code)
		}
	}
	if rec := do(h, "PUT", "/api/admin/categories/"+id, "admin", `{"name":"K","slug":"kaos","sizeGuide":""}`); decodeMap(t, rec)["sizeGuide"] != "" {
		t.Error("panduan tidak terhapus")
	}
}
