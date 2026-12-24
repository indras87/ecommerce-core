package httpapi

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"ecommerce-core/backend/internal/jobs"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/testutil"
)

func TestWishlistFlow(t *testing.T) {
	h, pool := newAPI(t)
	a := testutil.MakeProduct(t, pool, 0)
	testutil.MakeVariant(t, pool, testutil.VariantOpts{ProductID: a, Stock: 1})
	path := "/api/wishlist/" + itoa(a)
	for range 2 {
		if rec := do(h, "PUT", path, "user", ""); rec.Code != 204 {
			t.Fatal(rec.Code, rec.Body.String())
		}
	}
	list := func() map[string]any { return decodeMap(t, do(h, "GET", "/api/wishlist", "user", "")) }
	if list()["total"] != float64(1) || decodeMap(t, do(h, "GET", path, "user", ""))["saved"] != true {
		t.Errorf("daftar: %v", list())
	}
	if n := decodeMap(t, do(h, "GET", "/api/wishlist", "admin", ""))["total"]; n != float64(0) {
		t.Errorf("milik orang lain terlihat: %v", n)
	}
	if rec := do(h, "PUT", "/api/wishlist/999999", "user", ""); rec.Code != 404 {
		t.Errorf("produk tidak ada: %d", rec.Code)
	}
	for range 2 {
		if rec := do(h, "DELETE", path, "user", ""); rec.Code != 204 {
			t.Fatal(rec.Code)
		}
	}
	do(h, "PUT", path, "user", "")
	if _, err := pool.Exec(t.Context(), `DELETE FROM products WHERE id=$1`, a); err != nil {
		t.Fatal(err)
	}
	if list()["total"] != float64(0) {
		t.Error("produk terhapus masih di wishlist")
	}
}

func TestWishlistLimit(t *testing.T) {
	h, pool := newAPI(t)
	p := testutil.MakeProduct(t, pool, 0)
	if _, err := pool.Exec(t.Context(), `INSERT INTO products (name, slug, short_description, description, category_id, weight_grams)
		SELECT 'x', 'x-'||g, 'x', 'x', category_id, 1 FROM products, generate_series(1,200) g WHERE id=$1`, p); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO wishlists (user_id, product_id) SELECT 'u1', id FROM products WHERE id<>$1`, p); err != nil {
		t.Fatal(err)
	}
	wantError(t, do(h, "PUT", "/api/wishlist/"+itoa(p), "user", ""), http.StatusConflict, "wishlist_full")
}

func TestStockAlertRules(t *testing.T) {
	h, pool := newAPI(t)
	empty := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 1})
	if _, err := pool.Exec(t.Context(), `UPDATE product_variants SET stock=0 WHERE id=$1`, empty); err != nil {
		t.Fatal(err)
	}
	full := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 3})
	body := func(id int64) string { return `{"variantId":` + itoa(id) + `}` }
	for range 2 {
		if rec := do(h, "POST", "/api/stock-alerts", "user", body(empty)); rec.Code != 204 {
			t.Fatal(rec.Code, rec.Body.String())
		}
	}
	wantError(t, do(h, "POST", "/api/stock-alerts", "user", body(full)), 409, "in_stock")
	wantError(t, do(h, "POST", "/api/stock-alerts", "admin", body(empty)), 400, "email_required")
	wantError(t, do(h, "POST", "/api/stock-alerts", "user", body(999999)), 404, "not_found")
	if n := one[int64](t, pool, `SELECT count(*) FROM stock_alerts`); n != 1 {
		t.Errorf("permintaan: %d", n)
	}
}

func TestRestockSendsOnce(t *testing.T) {
	_, pool := newAPI(t)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 1})
	exec := func(sql string) {
		if _, err := pool.Exec(context.Background(), sql, v); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE product_variants SET stock=0 WHERE id=$1`)
	exec(`INSERT INTO stock_alerts (variant_id, user_id, email, name) VALUES ($1,'u1','a@x.id','Rani Putri'), ($1,'u2','b@x.id','')`)
	m := &mail.Fake{}
	j := &jobs.Restock{Pool: pool, Mailer: m, StoreURL: "http://toko.test", Clock: time.Now}
	if n, err := j.RunOnce(t.Context()); n != 0 || err != nil {
		t.Fatal("masih habis:", n, err)
	}
	exec(`UPDATE product_variants SET stock=3 WHERE id=$1`)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, err := j.RunOnce(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	sent := m.Messages()
	if len(sent) != 2 || !strings.Contains(sent[0].HTML+sent[1].HTML, "Sudah tersedia lagi, Rani") || !strings.Contains(sent[0].HTML, "http://toko.test/products/") {
		t.Fatalf("email: %d", len(sent))
	}
	exec(`UPDATE product_variants SET stock=0 WHERE id=$1`)
	exec(`UPDATE product_variants SET stock=2 WHERE id=$1`)
	if n, _ := j.RunOnce(t.Context()); n != 0 {
		t.Error("dikirim dua kali")
	}
}
