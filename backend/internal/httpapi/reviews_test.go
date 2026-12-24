package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"ecommerce-core/backend/internal/testutil"
)

func reviewsPath(orderID int64) string { return "/api/orders/" + itoa(orderID) + "/reviews" }

func reviewJSON(item int64, rating int, body string, photos ...string) string {
	b, _ := json.Marshal(map[string]any{"orderItemId": item, "rating": rating, "body": body, "photoUrls": append([]string{}, photos...)})
	return string(b)
}

func (e *returnsEnv) review(t *testing.T, orderID int64, items ...string) *httptest.ResponseRecorder {
	t.Helper()
	return do(e.h, "PUT", reviewsPath(orderID), "user", `{"items":[`+strings.Join(items, ",")+`]}`)
}

func (e *returnsEnv) productOf(t *testing.T, item int64) int64 {
	return one[int64](t, e.pool, `SELECT v.product_id FROM order_items i JOIN product_variants v ON v.id=i.variant_id WHERE i.id=$1`, item)
}

func TestReviewFullFlow(t *testing.T) {
	e := newReturnsEnv(t)
	id, item1, item2 := e.newOrder(t)
	e.exec(t, `UPDATE orders SET customer_name='Rani Putri' WHERE id=$1`, id)
	list := func() map[string]any {
		return decodeMap(t, do(e.h, "GET", "/api/orders", "user", ""))["items"].([]any)[0].(map[string]any)
	}
	if n := list()["toReview"]; n != float64(2) {
		t.Errorf("toReview sebelum: %v", n)
	}
	if rec := e.review(t, id, reviewJSON(item1, 5, "  Adem dan pas.  ", retPhoto)); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if n := list()["toReview"]; n != float64(1) {
		t.Errorf("toReview sesudah: %v", n)
	}

	// Pembeli melihat ulasannya di detail pesanan.
	view := decodeMap(t, do(e.h, "GET", "/api/orders/"+itoa(id), "user", ""))
	items := view["items"].([]any)
	first, second := items[0].(map[string]any), items[1].(map[string]any)
	if r, _ := first["review"].(map[string]any); r["rating"] != float64(5) || r["body"] != "Adem dan pas." || r["hidden"] != false {
		t.Errorf("ulasan di pesanan: %v", first["review"])
	}
	if second["review"] != nil || second["reviewable"] != true || view["reviewerName"] != "Rani P." {
		t.Errorf("barang kedua %v, nama %v", second, view["reviewerName"])
	}

	// Semua orang melihatnya di halaman produk, tanpa email atau nama lengkap.
	pid := itoa(e.productOf(t, item1))
	rec := do(e.h, "GET", "/api/products/"+pid+"/reviews", "", "")
	got := decodeMap(t, rec)["items"].([]any)[0].(map[string]any)
	if got["author"] != "Rani P." || got["rating"] != float64(5) || got["size"] == "" || strings.Contains(rec.Body.String(), "Putri") || strings.Contains(rec.Body.String(), "@") {
		t.Errorf("publik: %s", rec.Body.String())
	}
	sum := func() map[string]any {
		return decodeMap(t, do(e.h, "GET", "/api/products/"+pid, "", ""))["reviews"].(map[string]any)
	}
	if s := sum(); s["average"] != float64(5) || s["count"] != float64(1) || s["photoCount"] != float64(1) || len(s["photos"].([]any)) != 1 {
		t.Errorf("ringkasan: %v", s)
	}

	// Mengubah tidak menambah ulasan baru.
	if rec := e.review(t, id, reviewJSON(item1, 3, ""), reviewJSON(item2, 4, "")); rec.Code != 200 {
		t.Fatalf("ubah: %d %s", rec.Code, rec.Body.String())
	}
	if n := one[int64](t, e.pool, `SELECT count(*) FROM product_reviews`); n != 2 {
		t.Errorf("jumlah ulasan %d", n)
	}
	if s := sum(); s["average"] != float64(3) || s["photoCount"] != float64(0) {
		t.Errorf("setelah diubah: %v", s)
	}

	// Admin membalas, lalu menyembunyikan dan menampilkan lagi.
	rid := itoa(one[int64](t, e.pool, `SELECT id FROM product_reviews WHERE order_item_id=$1`, item1))
	if rec := do(e.h, "PUT", "/api/admin/reviews/"+rid+"/reply", "admin", `{"reply":" Terima kasih "}`); rec.Code != 200 {
		t.Fatalf("balas: %d", rec.Code)
	}
	public := func() map[string]any { return decodeMap(t, do(e.h, "GET", "/api/products/"+pid+"/reviews", "", "")) }
	if r := public()["items"].([]any)[0].(map[string]any); r["reply"] != "Terima kasih" {
		t.Errorf("balasan: %v", r["reply"])
	}
	do(e.h, "POST", "/api/admin/reviews/"+rid+"/hide", "admin", "")
	if public()["total"] != float64(0) || sum()["count"] != float64(0) || sum()["average"] != float64(0) {
		t.Error("ulasan tersembunyi masih tampil atau terhitung")
	}
	detail := func() map[string]any {
		return decodeMap(t, do(e.h, "GET", "/api/admin/reviews/"+rid, "admin", ""))
	}
	if d := detail(); d["hidden"] != true || d["editedWhileHidden"] != false || d["customerEmail"] == "" || d["orderId"] != float64(id) {
		t.Errorf("detail admin: %v", d)
	}
	// Mengubah ulasan yang disembunyikan tidak menampilkannya diam-diam.
	e.review(t, id, reviewJSON(item1, 4, "Sudah saya perbaiki"))
	if d := detail(); d["hidden"] != true || d["editedWhileHidden"] != true || public()["total"] != float64(0) {
		t.Errorf("diubah saat tersembunyi: %v", d)
	}
	do(e.h, "POST", "/api/admin/reviews/"+rid+"/show", "admin", "")
	if public()["total"] != float64(1) || detail()["hidden"] != false {
		t.Error("ulasan tidak tampil lagi")
	}
}

func TestReviewSubmitErrors(t *testing.T) {
	e := newReturnsEnv(t)
	id, item1, item2 := e.newOrder(t)
	other, otherItem, _ := e.newOrder(t)
	_ = other
	for name, c := range map[string]struct {
		items string
		code  int
		err   string
	}{
		"kosong":            {``, 400, "validation_error"},
		"bintang 0":         {reviewJSON(item1, 0, ""), 400, "validation_error"},
		"bintang 6":         {reviewJSON(item1, 6, ""), 400, "validation_error"},
		"tulisan 1001":      {reviewJSON(item1, 5, strings.Repeat("a", 1001)), 400, "validation_error"},
		"4 foto":            {reviewJSON(item1, 5, "", retPhoto, retPhoto, retPhoto, retPhoto), 400, "validation_error"},
		"foto dari luar":    {reviewJSON(item1, 5, "", "https://situs-lain.example/a.jpg"), 422, "invalid_photo_url"},
		"barang ganda":      {reviewJSON(item1, 5, "") + "," + reviewJSON(item1, 4, ""), 400, "validation_error"},
		"barang order lain": {reviewJSON(item2, 5, "") + "," + reviewJSON(otherItem, 5, ""), 400, "validation_error"},
	} {
		if rec := e.review(t, id, c.items); rec.Code != c.code || errCode(t, rec) != c.err {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
	if rec := do(e.h, "PUT", reviewsPath(id), "other", `{"items":[`+reviewJSON(item1, 5, "")+`]}`); rec.Code != 404 {
		t.Errorf("order milik orang lain: %d", rec.Code)
	}
	for _, st := range []string{"pending_payment", "paid", "shipped", "cancelled", "refunded"} {
		e.exec(t, `UPDATE orders SET status=$2 WHERE id=$1`, id, st)
		wantError(t, e.review(t, id, reviewJSON(item1, 5, "")), 409, "order_not_reviewable")
		if v := decodeMap(t, do(e.h, "GET", "/api/orders/"+itoa(id), "user", "")); v["items"].([]any)[0].(map[string]any)["reviewable"] != false {
			t.Errorf("%s: barang ditandai bisa diulas", st)
		}
	}
	if n := one[int64](t, e.pool, `SELECT count(*) FROM product_reviews`); n != 0 {
		t.Errorf("ulasan tersimpan: %d", n)
	}
}

func TestReviewProductDeleted(t *testing.T) {
	e := newReturnsEnv(t)
	id, item1, item2 := e.newOrder(t)
	e.review(t, id, reviewJSON(item1, 5, "Bagus"))
	e.exec(t, `DELETE FROM products`)
	// Ulasan lama tetap ada untuk pembeli dan admin, dan masih bisa diubah.
	if rec := e.review(t, id, reviewJSON(item1, 4, "")); rec.Code != 200 {
		t.Errorf("ubah: %d %s", rec.Code, rec.Body.String())
	}
	wantError(t, e.review(t, id, reviewJSON(item2, 5, "")), 409, "product_gone")
	if d := decodeMap(t, do(e.h, "GET", "/api/admin/reviews/1", "admin", "")); d["product"] != nil || d["productName"] == "" {
		t.Errorf("detail admin: %v", d)
	}
	if n := decodeMap(t, do(e.h, "GET", "/api/orders", "user", ""))["items"].([]any)[0].(map[string]any)["toReview"]; n != float64(0) {
		t.Errorf("toReview %v", n)
	}
}

func TestReviewConcurrentSubmitKeepsOne(t *testing.T) {
	e := newReturnsEnv(t)
	id, item1, _ := e.newOrder(t)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			if rec := e.review(t, id, reviewJSON(item1, i%5+1, "")); rec.Code != 200 {
				t.Errorf("%d %s", rec.Code, rec.Body.String())
			}
		})
	}
	wg.Wait()
	if n := one[int64](t, e.pool, `SELECT count(*) FROM product_reviews`); n != 1 {
		t.Errorf("ulasan: %d", n)
	}
}

func TestReviewListPublic(t *testing.T) {
	e := newReturnsEnv(t)
	product := testutil.MakeProduct(t, e.pool, 0)
	variant := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{ProductID: product, Stock: 100})
	for i, r := range []struct {
		rating int
		photo  bool
		hidden bool
	}{{5, true, false}, {5, false, false}, {4, false, false}, {3, false, false}, {1, true, false}, {1, true, true}} {
		id := testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: "delivered", Items: []testutil.ItemOpts{{VariantID: variant, Quantity: 1}}})
		photos := "{}"
		if r.photo {
			photos = "{" + retPhoto + "}"
		}
		e.exec(t, `INSERT INTO product_reviews (order_item_id, product_id, author_name, rating, photo_urls, hidden_at, created_at)
			SELECT i.id, $2, 'A', $3, $4::text[], CASE WHEN $5 THEN now() END, now() - make_interval(mins => $6) FROM order_items i WHERE i.order_id=$1`, id, product, r.rating, photos, r.hidden, i)
	}
	path := "/api/products/" + itoa(product) + "/reviews"
	for q, want := range map[string]float64{"": 5, "?filter=photos": 2, "?filter=high": 3, "?filter=low": 2} {
		if got := decodeMap(t, do(e.h, "GET", path+q, "", "")); got["total"] != want || float64(len(got["items"].([]any))) != want {
			t.Errorf("%q: %v", q, got["total"])
		}
	}
	page := decodeMap(t, do(e.h, "GET", path+"?limit=2&offset=1", "", ""))
	if it := page["items"].([]any); page["total"] != float64(5) || len(it) != 2 || it[1].(map[string]any)["rating"] != float64(4) {
		t.Errorf("halaman: %v", page)
	}
	for _, q := range []string{"filter=aneh", "limit=0", "limit=101", "offset=-1"} {
		if rec := do(e.h, "GET", path+"?"+q, "", ""); rec.Code != 400 {
			t.Errorf("%s: %d", q, rec.Code)
		}
	}
	s := decodeMap(t, do(e.h, "GET", "/api/products/"+itoa(product), "", ""))["reviews"].(map[string]any)
	if s["average"] != 3.6 || s["count"] != float64(5) || s["photoCount"] != float64(2) || s["stars"].([]any)[4] != float64(2) {
		t.Errorf("ringkasan: %v", s) // (5+5+4+3+1)/5 = 3,6
	}
	// Produk tanpa ulasan: angka nol dan daftar kosong, bukan null.
	empty := testutil.MakeProduct(t, e.pool, 0)
	testutil.MakeVariant(t, e.pool, testutil.VariantOpts{ProductID: empty, Stock: 1})
	if b := do(e.h, "GET", "/api/products/"+itoa(empty), "", "").Body.String(); !strings.Contains(b, `"reviews":{"average":0,"count":0,"stars":[0,0,0,0,0],"photos":[],"photoCount":0}`) {
		t.Errorf("%s", b)
	}

	for q, want := range map[string]float64{"": 6, "?filter=unreplied": 5, "?filter=low": 2, "?filter=hidden": 1} {
		if got := decodeMap(t, do(e.h, "GET", "/api/admin/reviews"+q, "admin", "")); got["total"] != want || float64(len(got["items"].([]any))) != want {
			t.Errorf("admin %q: %v", q, got["total"])
		}
	}
	if rec := do(e.h, "GET", "/api/admin/reviews?filter=photos", "admin", ""); rec.Code != 400 {
		t.Errorf("saringan admin tidak dikenal: %d", rec.Code)
	}
	if rec := do(e.h, "PUT", "/api/admin/reviews/1/reply", "admin", `{"reply":"`+strings.Repeat("a", 1001)+`"}`); rec.Code != 400 {
		t.Errorf("balasan 1001 karakter: %d", rec.Code)
	}
	if rec := do(e.h, "PUT", "/api/admin/reviews/1/reply", "admin", `{"reply":""}`); rec.Code != 200 {
		t.Errorf("hapus balasan: %d", rec.Code)
	}
}
