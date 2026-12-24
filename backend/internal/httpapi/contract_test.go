package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	svix "github.com/svix/svix-webhooks/go"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/refund"
	"ecommerce-core/backend/internal/returns"
	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/testutil"
)

// Kontrak yang berlaku untuk semua rute. TestContractCoversEveryRoute gagal bila ada rute yang belum
// terdaftar di sini, jadi rute baru tidak bisa lolos tanpa hak akses yang diuji.

type access int

const (
	public   access = iota // tanpa login
	login                  // pengguna mana pun yang login
	admin                  // hanya admin
	provider               // webhook: tanda tangan provider, bukan token
)

type route struct {
	method, path string // path memakai {id} untuk parameter
	access       access
	body         string // body yang lolos pemeriksaan bentuk; kosong bila rute tidak membaca body
	paged        bool   // menerima limit dan offset
	db           bool   // menyentuh database sebelum menjawab
}

const (
	bodyCategory = `{"name":"Kaos","slug":"kaos"}`
	bodyProduct  = `{"name":"Kaos","shortDescription":"Kaos","description":"Kaos katun","categorySlug":"kaos","weightGrams":200,"images":{"black":"https://res.cloudinary.com/demo/image/upload/a.jpg"},"photos":[]}`
	bodyVariant  = `{"sku":"SKU-X","size":"m","color":"black","price":1000,"stock":1}`
	bodyVoucher  = `{"code":"HEMAT","type":"fixed","value":1000,"minSubtotal":0,"startsAt":"2030-01-01T00:00:00Z","endsAt":"2030-02-01T00:00:00Z","isActive":true}`
	bodyBanner   = `{"slot":"announcement","title":"Halo","isActive":true,"sortOrder":1}`
	bodyItems    = `{"items":[{"variantId":1,"quantity":1}]}`
)

var routes = []route{
	{"GET", "/health", public, "", false, false}, // punya aturan sendiri: TestHealthDatabaseDown
	{"GET", "/api/categories", public, "", false, true},
	{"GET", "/api/products", public, "", true, true},
	{"GET", "/api/products/{id}", public, "", false, true},
	{"GET", "/api/banners", public, "", false, true},
	{"GET", "/api/products/{id}/reviews", public, "", false, true}, // paginasi: TestReviewListPublic
	{"POST", "/api/cart/validate", public, bodyItems, false, true},

	{"POST", "/api/vouchers/check", login, `{"code":"HEMAT","items":[{"variantId":1,"quantity":1}],"shippingCost":0}`, false, true},
	{"POST", "/api/shipping/rates", login, `{"address":` + validAddr + `,"items":[{"variantId":1,"quantity":1}]}`, false, true},
	{"POST", "/api/checkout", login, checkoutBody(`[{"variantId":1,"quantity":1}]`, ""), false, true},
	{"GET", "/api/addresses", login, "", false, true},
	{"GET", "/api/wishlist", login, "", true, true},
	{"GET", "/api/wishlist/{id}", login, "", false, true},
	{"PUT", "/api/wishlist/{id}", login, "", false, true},
	{"DELETE", "/api/wishlist/{id}", login, "", false, true},
	{"POST", "/api/stock-alerts", login, `{"variantId":1}`, false, true},
	{"GET", "/api/orders", login, "", true, true},
	{"GET", "/api/orders/{id}", login, "", false, true},
	{"GET", "/api/orders/{id}/payment", login, "", false, true},
	{"POST", "/api/orders/{id}/returns", login, returnBody(1, 1, ""), false, true},
	{"PUT", "/api/orders/{id}/reviews", login, `{"items":[{"orderItemId":1,"rating":5,"body":"","photoUrls":[]}]}`, false, true},
	{"GET", "/api/returns", login, "", true, true},
	{"GET", "/api/returns/{id}", login, "", false, true},
	{"POST", "/api/returns/{id}/cancel", login, "", false, true},
	{"POST", "/api/returns/{id}/ship-back", login, `{"courier":"JNE","trackingNumber":"JNE123456"}`, false, true},

	{"POST", "/api/admin/categories", admin, bodyCategory, false, true},
	{"PUT", "/api/admin/categories/{id}", admin, bodyCategory, false, true},
	{"DELETE", "/api/admin/categories/{id}", admin, "", false, true},
	{"POST", "/api/admin/products", admin, strings.TrimSuffix(bodyProduct, "}") + `,"variants":[` + bodyVariant + `]}`, false, true},
	{"GET", "/api/admin/products", admin, "", true, true},
	{"GET", "/api/admin/orders/export", admin, "", false, true},
	{"GET", "/api/admin/audit", admin, "", true, true},
	{"GET", "/api/admin/products/{id}", admin, "", false, true},
	{"PUT", "/api/admin/products/{id}", admin, bodyProduct, false, true},
	{"DELETE", "/api/admin/products/{id}", admin, "", false, true},
	{"POST", "/api/admin/products/{id}/variants", admin, bodyVariant, false, true},
	{"PUT", "/api/admin/variants/{id}", admin, `{"sku":"SKU-X","price":1000}`, false, true},
	{"DELETE", "/api/admin/variants/{id}", admin, "", false, true},
	{"GET", "/api/admin/inventory/variants", admin, "", true, true},
	{"GET", "/api/admin/inventory/low-stock", admin, "", false, true},
	{"GET", "/api/admin/inventory/movements", admin, "", true, true},
	{"POST", "/api/admin/inventory/variants/{id}/adjust", admin, `{"delta":1,"note":"Hitung ulang"}`, false, true},
	{"GET", "/api/admin/vouchers", admin, "", true, true},
	{"GET", "/api/admin/vouchers/{id}", admin, "", false, true},
	{"POST", "/api/admin/vouchers", admin, bodyVoucher, false, true},
	{"PUT", "/api/admin/vouchers/{id}", admin, strings.Replace(bodyVoucher, `"code":"HEMAT",`, "", 1), false, true},
	{"DELETE", "/api/admin/vouchers/{id}", admin, "", false, true},
	{"GET", "/api/admin/banners", admin, "", false, true},
	{"GET", "/api/admin/banners/{id}", admin, "", false, true},
	{"POST", "/api/admin/banners", admin, bodyBanner, false, true},
	{"PUT", "/api/admin/banners/{id}", admin, bodyBanner, false, true},
	{"DELETE", "/api/admin/banners/{id}", admin, "", false, true},
	{"GET", "/api/admin/stats/orders-chart", admin, "", false, true},
	{"GET", "/api/admin/dashboard", admin, "", false, true},
	{"GET", "/api/admin/counts", admin, "", false, true},
	{"GET", "/api/admin/orders", admin, "", true, true},
	{"GET", "/api/admin/orders/{id}", admin, "", false, true},
	{"POST", "/api/admin/orders/{id}/shipment", admin, "", false, true},
	{"POST", "/api/admin/orders/{id}/shipment/simulate-next", admin, "", false, true},
	{"POST", "/api/admin/orders/{id}/refunds", admin, `{"amount":1000,"reason":"Barang cacat"}`, false, true},
	{"POST", "/api/admin/orders/{id}/cancel-refund", admin, `{"reason":"Stok habis"}`, false, true},
	{"GET", "/api/admin/returns", admin, "", true, true},
	{"GET", "/api/admin/returns/{id}", admin, "", false, true},
	{"POST", "/api/admin/returns/{id}/approve", admin, `{"note":""}`, false, true},
	{"POST", "/api/admin/returns/{id}/reject", admin, `{"note":"Sudah dipakai"}`, false, true},
	{"POST", "/api/admin/returns/{id}/receive", admin, `{"items":[{"returnItemId":1,"restock":true}]}`, false, true},
	{"POST", "/api/admin/returns/{id}/refund", admin, `{"amount":1000,"reason":"Barang rusak"}`, false, true},
	{"GET", "/api/admin/reviews", admin, "", true, true},
	{"GET", "/api/admin/reviews/{id}", admin, "", false, true},
	{"PUT", "/api/admin/reviews/{id}/reply", admin, `{"reply":"Terima kasih"}`, false, true},
	{"POST", "/api/admin/reviews/{id}/hide", admin, "", false, true},
	{"POST", "/api/admin/reviews/{id}/show", admin, "", false, true},
	// Data user ada di Clerk, bukan di database.
	{"GET", "/api/admin/users", admin, "", true, false},
	{"GET", "/api/admin/users/{id}", admin, "", false, false},
	{"POST", "/api/admin/users", admin, `{"firstName":"Rani","lastName":"P","username":"rani","emailAddress":["rani@example.com"],"password":"rahasia-123"}`, false, false},
	{"DELETE", "/api/admin/users/{id}", admin, "", false, false},

	{"POST", "/webhooks/payments/fake", provider, "", false, false},
	{"POST", "/webhooks/shipping/fake", provider, "", false, false},
	{"POST", "/webhooks/clerk", provider, "", false, false},
}

// optionalBody: rute yang sah dipanggil tanpa body; catatan, nominal, dan alasan punya nilai bawaan.
var optionalBody = map[string]bool{
	"/api/admin/returns/{id}/approve": true,
	"/api/admin/returns/{id}/reject":  true,
	"/api/admin/returns/{id}/refund":  true,
}

func (r route) url(id string) string { return strings.ReplaceAll(r.path, "{id}", id) }
func (r route) hasID() bool          { return strings.Contains(r.path, "{id}") }
func (r route) token() string {
	return map[access]string{login: "user", admin: "admin"}[r.access]
}

type stubSim struct{}

func (stubSim) SimulateNext(context.Context, string, shipping.Status) (shipping.Status, error) {
	return shipping.StatusInTransit, nil
}

// newFullRouter memasang semua dependensi sehingga semua rute terdaftar.
func newFullRouter(t *testing.T) (http.Handler, *pgxpool.Pool) {
	t.Helper()
	pool := testutil.NewDB(t)
	wh, err := svix.NewWebhook(clerkSecret)
	if err != nil {
		t.Fatal(err)
	}
	m, pay, ship := &mail.Fake{}, &payment.Fake{}, &shipping.Fake{}
	orders := order.NewService(pool, nil, 30*time.Minute)
	orders.Shipping, orders.Mailer = ship, m
	refunds := refund.NewService(pool, pay, m)
	return NewRouter(Deps{
		Pool: pool, Verifier: testVerifier, LowStockThreshold: 5, Shipping: ship, ShippingSimulator: stubSim{},
		Payment: pay, StoreURL: storeURL, Orders: orders, Refunds: refunds, Mailer: m, Users: &auth.FakeDirectory{}, ClerkWebhook: wh,
		CloudinaryCloud: "demo", Returns: returns.NewService(pool, nil, m, 7, "demo", refunds),
	}), pool
}

// each menjalankan fn sebagai subtest untuk setiap rute yang dipilih, dengan satu router bersama.
func each(t *testing.T, pick func(route) bool, fn func(*testing.T, route)) {
	t.Helper()
	n := 0
	for _, r := range routes {
		if pick(r) {
			n++
			t.Run(r.method+" "+r.path, func(t *testing.T) { fn(t, r) })
		}
	}
	if n == 0 {
		t.Fatal("tidak ada rute yang cocok")
	}
}

func wantError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status || errCode(t, rec) != code {
		t.Errorf("got %d %q, want %d %s", rec.Code, rec.Body.String(), status, code)
	}
}

func TestContractCoversEveryRoute(t *testing.T) {
	h, _ := newFullRouter(t)
	known := map[string]bool{}
	for _, r := range routes {
		known[r.method+" "+r.path] = true
	}
	var missing []string
	err := chi.Walk(h.(chi.Routes), func(method, path string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		key := method + " " + path
		if !known[key] {
			missing = append(missing, key)
		}
		delete(known, key)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("rute belum terdaftar di contract_test.go: %v", missing)
	}
	if len(known) > 0 {
		t.Errorf("rute di contract_test.go sudah tidak ada di router: %v", known)
	}
}

func TestContractAccess(t *testing.T) {
	h, _ := newFullRouter(t)
	each(t, func(r route) bool { return r.access == login || r.access == admin }, func(t *testing.T, r route) {
		wantError(t, do(h, r.method, r.url("1"), "", r.body), 401, "unauthorized")
		wantError(t, do(h, r.method, r.url("1"), "token-palsu", r.body), 401, "unauthorized")
		if r.access == admin {
			wantError(t, do(h, r.method, r.url("1"), "user", r.body), 403, "forbidden")
		}
	})
	t.Run("rute publik tidak meminta login", func(t *testing.T) {
		each(t, func(r route) bool { return r.access == public }, func(t *testing.T, r route) {
			if rec := do(h, r.method, r.url("1"), "", r.body); rec.Code == 401 || rec.Code == 403 {
				t.Errorf("%d", rec.Code)
			}
		})
	})
	t.Run("webhook menolak body tanpa tanda tangan", func(t *testing.T) {
		each(t, func(r route) bool { return r.access == provider }, func(t *testing.T, r route) {
			rec := do(h, r.method, r.path, "admin", `{}`) // token admin tidak menggantikan tanda tangan
			if (rec.Code != 400 && rec.Code != 401) || errCode(t, rec) != "invalid_signature" {
				t.Errorf("%d %q", rec.Code, rec.Body.String())
			}
		})
	})
}

func TestContractInvalidID(t *testing.T) {
	h, _ := newFullRouter(t)
	each(t, route.hasID, func(t *testing.T, r route) {
		for _, id := range []string{"abc", "0", "-1", "1.5", "99999999999999999999", "999999"} {
			if rec := do(h, r.method, r.url(id), r.token(), r.body); rec.Code != 404 || errCode(t, rec) != "not_found" {
				t.Errorf("id %s: %d %q", id, rec.Code, rec.Body.String())
			}
		}
	})
}

func TestContractInvalidJSON(t *testing.T) {
	h, _ := newFullRouter(t)
	each(t, func(r route) bool { return r.body != "" }, func(t *testing.T, r route) {
		for name, body := range map[string]string{
			"kosong":         ``,
			"terpotong":      `{"a":`,
			"bukan objek":    `[]`,
			"field asing":    `{"fieldAsing":1,` + r.body[1:],
			"lebih dari 1MB": `{"x":"` + strings.Repeat("a", 1<<20) + `"}`,
		} {
			if body == "" && optionalBody[r.path] {
				continue
			}
			if rec := do(h, r.method, r.url("1"), r.token(), body); rec.Code != 400 || errCode(t, rec) != "invalid_json" {
				t.Errorf("%s: %d %.120q", name, rec.Code, rec.Body.String())
			}
		}
	})
}

func TestContractPaging(t *testing.T) {
	h, _ := newFullRouter(t)
	each(t, func(r route) bool { return r.paged }, func(t *testing.T, r route) {
		for _, q := range []string{"limit=0", "limit=-1", "limit=101", "limit=abc", "offset=-1", "offset=abc", "offset=2147483648"} {
			if rec := do(h, r.method, r.path+"?"+q, r.token(), ""); rec.Code != 400 {
				t.Errorf("%s: %d %q", q, rec.Code, rec.Body.String())
			}
		}
		rec := do(h, r.method, r.path+"?limit=100&offset=5", r.token(), "")
		if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"items":[],"total":0}` {
			t.Errorf("kosong: %d %q", rec.Code, rec.Body.String())
		}
	})
}

func TestContractDatabaseDown(t *testing.T) {
	h, pool := newFullRouter(t)
	pool.Close()
	each(t, func(r route) bool { return r.db }, func(t *testing.T, r route) {
		rec := do(h, r.method, r.url("1"), r.token(), r.body)
		wantError(t, rec, 500, "internal_error")
		if b := rec.Body.String(); strings.Contains(b, "pool") || strings.Contains(b, "SQL") {
			t.Errorf("detail internal bocor: %s", b)
		}
	})
}

func TestHealthDatabaseDown(t *testing.T) {
	h, pool := newFullRouter(t)
	pool.Close()
	wantError(t, do(h, "GET", "/health", "", ""), 503, "db_unavailable")
}
