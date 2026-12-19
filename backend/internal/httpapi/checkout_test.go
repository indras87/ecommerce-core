package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/testutil"
)

const storeURL = "http://localhost:4321"

type checkoutEnv struct {
	h    http.Handler
	pool *pgxpool.Pool
	pay  *payment.Fake
}

func newCheckoutEnv(t *testing.T) checkoutEnv {
	t.Helper()
	pool := testutil.NewDB(t)
	ship := &shipping.Fake{RatesOut: []shipping.Rate{{Courier: "FAKE", Service: "REG", Price: 15000}}}
	orders := order.NewService(pool, nil, 30*time.Minute)
	orders.Shipping = ship
	pay := &payment.Fake{}
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, Shipping: ship, Orders: orders, Payment: pay, StoreURL: storeURL})
	return checkoutEnv{h, pool, pay}
}

func checkoutBody(items, voucher string) string {
	v := ""
	if voucher != "" {
		v = `,"voucherCode":"` + voucher + `"`
	}
	return `{"items":` + items + `,"address":` + validAddr + `,"shipping":{"courier":"FAKE","service":"REG"}` + v + `}`
}

func one[T any](t *testing.T, pool *pgxpool.Pool, sql string, args ...any) (v T) {
	t.Helper()
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return v
}

func TestCheckoutSuccess(t *testing.T) {
	e := newCheckoutEnv(t)
	v1 := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Price: 99000, Stock: 10})
	v2 := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Price: 119000, Stock: 4})
	testutil.MakeVoucher(t, e.pool, testutil.VoucherOpts{Code: "HEMAT10", Type: "percentage", Value: 10})

	rec := do(e.h, "POST", "/api/checkout", "user", checkoutBody("["+line(v1, 2)+","+line(v2, 1)+"]", "hemat10"))
	if rec.Code != 201 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	got := decodeMap(t, rec)
	subtotal := int64(99000*2 + 119000)
	wantTotal := subtotal - subtotal/10 + 15000
	pay := got["payment"].(map[string]any)
	ref, _ := pay["reference"].(string)
	if got["total"] != float64(wantTotal) || !strings.HasPrefix(ref, "PAY-") || pay["redirectUrl"] != "https://pay.example/"+ref || pay["expiresAt"] == "" {
		t.Fatalf("respons: %v", got)
	}
	orderID := int64(got["orderId"].(float64))

	if s := one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, orderID); s != "pending_payment" {
		t.Errorf("status %s", s)
	}
	if n := one[int](t, e.pool, `SELECT count(*) FROM order_items WHERE order_id=$1`, orderID); n != 2 {
		t.Errorf("item %d", n)
	}
	if one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v1) != 8 || one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v2) != 3 {
		t.Error("stok tidak terpotong")
	}
	var redirect, provRef string
	if err := e.pool.QueryRow(context.Background(), `SELECT redirect_url, provider_reference FROM payments WHERE order_id=$1`, orderID).Scan(&redirect, &provRef); err != nil {
		t.Fatal(err)
	}
	if redirect != "https://pay.example/"+ref || provRef != "FAKE-"+ref {
		t.Errorf("redirect/provider ref tidak tersimpan: %q %q", redirect, provRef)
	}
	if one[string](t, e.pool, `SELECT provider FROM payments WHERE order_id=$1`, orderID) != "fake" {
		t.Error("payments.provider harus nama provider")
	}

	calls := e.pay.CreateCalls()
	if len(calls) != 1 {
		t.Fatalf("CreatePayment dipanggil %d kali", len(calls))
	}
	c := calls[0]
	if c.Reference != ref || c.Amount != wantTotal || c.ReturnURL != storeURL+"/orders/"+itoa(orderID)+"/result" ||
		c.Customer.Email != "u@x.id" || c.Customer.Phone != "081234567890" || len(c.Items) != 2 || c.ExpiresAt.IsZero() {
		t.Errorf("CreateRequest: %+v", c)
	}
}

func TestCheckoutRequiresLogin(t *testing.T) {
	e := newCheckoutEnv(t)
	if rec := do(e.h, "POST", "/api/checkout", "", `{}`); rec.Code != 401 {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestCheckoutOutOfStock409(t *testing.T) {
	e := newCheckoutEnv(t)
	ok := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	a := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 0})
	b := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 1})

	rec := do(e.h, "POST", "/api/checkout", "user", checkoutBody("["+line(b, 3)+","+line(ok, 1)+","+line(a, 1)+"]", ""))
	if rec.Code != 409 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code    string
			Details struct {
				Items []struct{ VariantId, Requested, Available int64 }
			}
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	items := body.Error.Details.Items
	if body.Error.Code != "out_of_stock" || len(items) != 2 ||
		items[0].VariantId != a || items[0].Requested != 1 || items[0].Available != 0 ||
		items[1].VariantId != b || items[1].Requested != 3 || items[1].Available != 1 {
		t.Fatalf("body: %+v", body)
	}
	if one[int](t, e.pool, `SELECT count(*) FROM orders`) != 0 || len(e.pay.CreateCalls()) != 0 {
		t.Error("tidak boleh ada order atau panggilan provider")
	}
}

func TestCheckoutProviderFailureCompensates(t *testing.T) {
	e := newCheckoutEnv(t)
	e.pay.CreateFn = func(context.Context, payment.CreateRequest) (payment.Payment, error) {
		return payment.Payment{}, errors.New("provider mati")
	}
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
	testutil.MakeVoucher(t, e.pool, testutil.VoucherOpts{Code: "SEKALI", UsageLimit: 1})

	rec := do(e.h, "POST", "/api/checkout", "user", checkoutBody("["+line(v, 2)+"]", "SEKALI"))
	if rec.Code != 502 || errCode(t, rec) != "payment_provider_error" || strings.Contains(rec.Body.String(), "provider mati") {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	if one[string](t, e.pool, `SELECT status FROM orders`) != "cancelled" || one[string](t, e.pool, `SELECT status FROM payments`) != "failed" {
		t.Error("order harus cancelled dan payment failed")
	}
	if one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 5 {
		t.Error("stok harus kembali")
	}
	if one[int](t, e.pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NULL`) != 0 {
		t.Error("redemption harus dilepas")
	}
	if one[int](t, e.pool, `SELECT count(*) FROM inventory_movements WHERE reason='order_released'`) != 1 {
		t.Error("harus ada tepat satu movement order_released")
	}
	// kuota kembali: pembeli lain bisa memakai voucher yang sama
	e.pay.CreateFn = nil
	if rec := do(e.h, "POST", "/api/checkout", "user", checkoutBody("["+line(v, 1)+"]", "SEKALI")); rec.Code != 201 {
		t.Fatalf("voucher harus bisa dipakai lagi: %d %q", rec.Code, rec.Body.String())
	}
}

// Byte NUL ditolak PostgreSQL (22021); tanpa validasi di depan, hasilnya 500.
func TestCheckoutRejectsControlCharacters(t *testing.T) {
	e := newCheckoutEnv(t)
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
	items := "[" + line(v, 1) + "]"
	cases := map[string]string{}
	for _, field := range []string{"recipientName", "address", "district"} {
		bad := strings.Replace(validAddr, `"`+field+`":"`, `"`+field+`":"x\u0000`, 1)
		cases[field] = strings.Replace(checkoutBody(items, ""), validAddr, bad, 1)
	}
	cases["voucherCode"] = checkoutBody(items, `PRO\u0000MO`)
	cases["courier"] = strings.Replace(checkoutBody(items, ""), `"courier":"FAKE"`, `"courier":"FA\u0000KE"`, 1)
	cases["service"] = strings.Replace(checkoutBody(items, ""), `"service":"REG"`, `"service":"RE\u0000G"`, 1)
	for name, body := range cases {
		if rec := do(e.h, "POST", "/api/checkout", "user", body); rec.Code != 400 || errCode(t, rec) != "validation_error" {
			t.Errorf("NUL di %s: %d %q", name, rec.Code, rec.Body.String())
		}
	}
	if one[int](t, e.pool, `SELECT count(*) FROM orders`) != 0 || one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 5 {
		t.Error("input ditolak tidak boleh mengubah data")
	}
}

func TestCheckoutTrimsAddressBeforeStoring(t *testing.T) {
	e := newCheckoutEnv(t)
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
	padded := strings.NewReplacer(`"Budi Santoso"`, `"  Budi Santoso "`, `"Jl. Merdeka No. 1"`, `" Jl. Merdeka No. 1  "`,
		`"Coblong"`, `" Coblong"`, `"Bandung"`, `"Bandung "`, `"Jawa Barat"`, `"  Jawa Barat  "`).Replace(validAddr)
	body := strings.Replace(checkoutBody("["+line(v, 1)+"]", ""), validAddr, padded, 1)
	if rec := do(e.h, "POST", "/api/checkout", "user", body); rec.Code != 201 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	var name, addr, district, city, province string
	if err := e.pool.QueryRow(context.Background(), `SELECT recipient_name, address, district, city, province FROM orders`).
		Scan(&name, &addr, &district, &city, &province); err != nil {
		t.Fatal(err)
	}
	if name != "Budi Santoso" || addr != "Jl. Merdeka No. 1" || district != "Coblong" || city != "Bandung" || province != "Jawa Barat" {
		t.Errorf("alamat tersimpan tidak terpangkas: %q %q %q %q %q", name, addr, district, city, province)
	}
}

// Provider sukses tetapi data pembayaran gagal disimpan (NUL ditolak PostgreSQL): pelanggan tidak punya URL bayar,
// jadi order dibatalkan dan responsnya 502 payment_provider_error, bukan 500 dengan order menggantung.
func TestCheckoutPaymentInfoSaveFailureCompensates(t *testing.T) {
	e := newCheckoutEnv(t)
	e.pay.CreateFn = func(context.Context, payment.CreateRequest) (payment.Payment, error) {
		return payment.Payment{ProviderRef: "REF\x00X", RedirectURL: "https://pay.example/x"}, nil
	}
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
	testutil.MakeVoucher(t, e.pool, testutil.VoucherOpts{Code: "SEKALI", UsageLimit: 1})

	rec := do(e.h, "POST", "/api/checkout", "user", checkoutBody("["+line(v, 2)+"]", "SEKALI"))
	if rec.Code != 502 || errCode(t, rec) != "payment_provider_error" {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	if one[string](t, e.pool, `SELECT status FROM orders`) != "cancelled" || one[string](t, e.pool, `SELECT status FROM payments`) != "failed" {
		t.Error("order harus cancelled dan payment failed")
	}
	if one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 5 ||
		one[int](t, e.pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NULL`) != 0 {
		t.Error("stok dan voucher harus kembali")
	}
}

func TestCheckoutIgnoresClientPrice(t *testing.T) {
	e := newCheckoutEnv(t)
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Price: 100000, Stock: 5})

	for _, extra := range []string{`"price":1`, `"total":1`, `"shippingCost":0`} {
		body := strings.Replace(checkoutBody("["+line(v, 1)+"]", ""), `{"items"`, `{`+extra+`,"items"`, 1)
		if rec := do(e.h, "POST", "/api/checkout", "user", body); rec.Code != 400 || errCode(t, rec) != "invalid_json" {
			t.Errorf("%s harus ditolak: %d %q", extra, rec.Code, rec.Body.String())
		}
	}
	line1 := `{"variantId":` + itoa(v) + `,"quantity":1,"price":1}`
	if rec := do(e.h, "POST", "/api/checkout", "user", checkoutBody("["+line1+"]", "")); rec.Code != 400 {
		t.Errorf("price di item harus ditolak: %d", rec.Code)
	}
	if one[int](t, e.pool, `SELECT count(*) FROM orders`) != 0 {
		t.Fatal("request ditolak tidak boleh membuat order")
	}

	rec := do(e.h, "POST", "/api/checkout", "user", checkoutBody("["+line(v, 1)+"]", ""))
	if rec.Code != 201 || decodeMap(t, rec)["total"] != float64(115000) {
		t.Fatalf("total harus dari database: %d %q", rec.Code, rec.Body.String())
	}
}

func TestCheckoutErrorMapping(t *testing.T) {
	e := newCheckoutEnv(t)
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Price: 100000, Stock: 5})
	testutil.MakeVoucher(t, e.pool, testutil.VoucherOpts{Code: "BESAR", MinSubtotal: 5000000})
	testutil.MakeVoucher(t, e.pool, testutil.VoucherOpts{Code: "MATI", Inactive: true})
	items := "[" + line(v, 1) + "]"
	badAddr := strings.Replace(checkoutBody(items, ""), `"phone":"081234567890"`, `"phone":"123"`, 1)
	badRate := strings.Replace(checkoutBody(items, ""), `"service":"REG"`, `"service":"XXX"`, 1)

	cases := []struct {
		name, token, body string
		status            int
		code              string
	}{
		{"voucher tidak ada", "user", checkoutBody(items, "NOPE"), 422, "voucher_not_found"},
		{"voucher min subtotal", "user", checkoutBody(items, "BESAR"), 422, "voucher_min_subtotal"},
		{"voucher nonaktif", "user", checkoutBody(items, "MATI"), 422, "voucher_inactive"},
		{"varian ganda", "user", checkoutBody("["+line(v, 1)+","+line(v, 1)+"]", ""), 400, "duplicate_variant"},
		{"tanpa email", "admin", checkoutBody(items, ""), 400, "email_required"},
		{"alamat salah", "user", badAddr, 400, "validation_error"},
		{"tarif tidak ada", "user", badRate, 400, "shipping_rate_not_found"},
		{"quantity 0", "user", checkoutBody("["+line(v, 0)+"]", ""), 400, "validation_error"},
		{"tanpa item", "user", checkoutBody("[]", ""), 400, "validation_error"},
		{"varian tidak ada", "user", checkoutBody("["+line(999999, 1)+"]", ""), 400, "variant_not_found"},
		{"json rusak", "user", `{`, 400, "invalid_json"},
	}
	for _, tc := range cases {
		rec := do(e.h, "POST", "/api/checkout", tc.token, tc.body)
		if rec.Code != tc.status || errCode(t, rec) != tc.code {
			t.Errorf("%s: want %d %s, got %d %q", tc.name, tc.status, tc.code, rec.Code, rec.Body.String())
		}
	}
	if one[int](t, e.pool, `SELECT count(*) FROM orders`) != 0 || one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 5 {
		t.Error("error checkout tidak boleh mengubah data")
	}
}

func TestCheckoutShippingProviderError502(t *testing.T) {
	e := newCheckoutEnv(t)
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
	pool := e.pool
	orders := order.NewService(pool, nil, time.Minute)
	orders.Shipping = &shipping.Fake{Err: errors.New("kurir mati")}
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, Orders: orders, Payment: e.pay, StoreURL: storeURL})
	rec := do(h, "POST", "/api/checkout", "user", checkoutBody("["+line(v, 1)+"]", ""))
	if rec.Code != 502 || errCode(t, rec) != "shipping_provider_error" || strings.Contains(rec.Body.String(), "kurir mati") {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
}

func TestPaymentPagesMountedOnlyWhenProvided(t *testing.T) {
	pool := testutil.NewDB(t)
	pages := chi.NewRouter() // seperti halaman dummy: rute relatif terhadap /dummy/payments
	pages.Get("/{reference}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("halaman " + chi.URLParam(r, "reference")))
	})
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, PaymentPages: pages})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/dummy/payments/PAY-1?amount=1", nil))
	if rec.Code != 200 || rec.Body.String() != "halaman PAY-1" {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	NewRouter(Deps{Pool: pool, Verifier: testVerifier}).ServeHTTP(rec, httptest.NewRequest("GET", "/dummy/payments/PAY-1", nil))
	if rec.Code != 404 {
		t.Fatalf("tanpa PaymentPages harus 404, got %d", rec.Code)
	}
}
