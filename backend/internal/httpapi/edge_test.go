package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/testutil"
)

// Kasus tepi per API yang tidak tertangkap contract_test.go maupun fault_test.go.

func TestBannerInputEdges(t *testing.T) {
	h, _ := newAPI(t)
	for body, field := range map[string]string{
		`{"slot":"announcement","title":"Halo","button2Label":"Lihat"}`:                        "link2Url",
		`{"slot":"announcement","title":"Halo","sortOrder":10000}`:                             "sortOrder",
		`{"slot":"announcement","title":"Halo","sortOrder":-1}`:                                "sortOrder",
		`{"slot":"announcement","title":"` + strings.Repeat("a", 81) + `"}`:                    "title",
		`{"slot":"announcement","title":"Halo","linkUrl":"//situs-lain.example"}`:              "linkUrl",
		`{"slot":"announcement","title":"Halo","linkUrl":"javascript:alert(1)"}`:               "linkUrl",
		`{"slot":"announcement","title":"Halo","imageUrl":"http://tanpa-https.example/a.jpg"}`: "imageUrl",
		`{"slot":"tidak-ada","title":"Halo"}`:                                                  "slot",
	} {
		rec := do(h, "POST", "/api/admin/banners", "admin", body)
		if rec.Code != 400 || errCode(t, rec) != "validation_error" || !strings.Contains(rec.Body.String(), field+":") {
			t.Errorf("%.90s: %d %q, want %s", body, rec.Code, rec.Body.String(), field)
		}
	}
}

func TestProductInputEdges(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	pid, _ := createKaos(t, h)
	path := "/api/admin/products/" + itoa(pid)
	for name, c := range map[string]struct{ from, to, field string }{
		"deskripsi 5001":     {`"description":"Kaos katun"`, `"description":"` + strings.Repeat("a", 5001) + `"`, "description"},
		"deskripsi kosong":   {`"description":"Kaos katun"`, `"description":" "`, "description"},
		"tanpa kategori":     {`"categorySlug":"kaos"`, `"categorySlug":""`, "categorySlug"},
		"kategori tidak ada": {`"categorySlug":"kaos"`, `"categorySlug":"tidak-ada"`, "categorySlug"},
		"nama kosong":        {`"name":"Kaos"`, `"name":""`, "name"},
		"berat nol":          {`"weightGrams":200`, `"weightGrams":0`, "weightGrams"},
	} {
		body := strings.Replace(bodyProduct, c.from, c.to, 1)
		if body == bodyProduct {
			t.Fatalf("%s: body tidak berubah", name)
		}
		rec := do(h, "PUT", path, "admin", body)
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), c.field+":") {
			t.Errorf("%s: %d %q", name, rec.Code, rec.Body.String())
		}
	}
	rec := do(h, "PUT", path, "admin", strings.Replace(bodyProduct, "Kaos katun", strings.Repeat("a", 5000), 1))
	if rec.Code != 200 {
		t.Errorf("deskripsi 5000 harus diterima: %d %q", rec.Code, rec.Body.String())
	}
}

func TestVariantIDBelowOne(t *testing.T) {
	h, _ := newAPI(t)
	for path, body := range map[string]string{
		"/api/cart/validate":  `{"items":[{"variantId":0,"quantity":1}]}`,
		"/api/vouchers/check": `{"code":"HEMAT","items":[{"variantId":-1,"quantity":1}],"shippingCost":0}`,
	} {
		if rec := do(h, "POST", path, "user", body); rec.Code != 400 || !strings.Contains(rec.Body.String(), "variantId") {
			t.Errorf("%s: %d %q", path, rec.Code, rec.Body.String())
		}
	}
}

func TestCheckoutNameFallsBackToRecipient(t *testing.T) {
	e := newCheckoutEnv(t)
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
	orders := order.NewService(e.pool, nil, 0)
	ship := &shipping.Fake{RatesOut: []shipping.Rate{{Courier: "FAKE", Service: "REG", Price: 15000}}}
	orders.Shipping = ship
	noName := auth.Fake{"user": {UserID: "u1", Email: "u@x.id"}}
	h := NewRouter(Deps{Pool: e.pool, Verifier: noName, Shipping: ship, Orders: orders, Payment: e.pay, StoreURL: storeURL})
	if rec := do(h, "POST", "/api/checkout", "user", checkoutBody(`[`+line(v, 1)+`]`, "")); rec.Code != 201 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	recipient := one[string](t, e.pool, `SELECT recipient_name FROM orders`)
	if got := e.pay.CreateCalls()[0].Customer.Name; got != recipient || got == "" {
		t.Errorf("nama ke provider %q, want %q", got, recipient)
	}
}

func TestDashboardDeletedProductShare(t *testing.T) {
	h, pool := newAPI(t)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	id := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{Status: "paid", Items: []testutil.ItemOpts{{VariantID: v, Quantity: 1}}})
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE payments SET status='paid', paid_at=now() WHERE order_id=$1`, id); err != nil {
		t.Fatal(err)
	}
	if rec := do(h, "DELETE", "/api/admin/products/"+itoa(one[int64](t, pool, `SELECT product_id FROM product_variants WHERE id=$1`, v)), "admin", ""); rec.Code != 204 {
		t.Fatalf("hapus produk: %d", rec.Code)
	}
	if rec := do(h, "GET", "/api/admin/dashboard", "admin", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"Produk dihapus"`) {
		t.Errorf("%d %q", rec.Code, rec.Body.String())
	}
}

// Webhook: provider mengirim sesuatu yang bertanda tangan benar tetapi isinya tidak dapat dipakai.

type brokenPay struct{ *payment.Fake }

func (brokenPay) ParseNotification(*http.Request) (payment.Notification, error) {
	return payment.Notification{}, errors.New("isi rusak: rahasia")
}

type brokenShip struct{ *shipping.Fake }

func (brokenShip) ParseNotification(*http.Request) (shipping.Notification, error) {
	return shipping.Notification{}, errors.New("isi rusak: rahasia")
}

func TestWebhookUnusableNotification(t *testing.T) {
	pool := testutil.NewDB(t)
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, Orders: order.NewService(pool, nil, 0),
		Payment: brokenPay{&payment.Fake{}}, Shipping: brokenShip{&shipping.Fake{}}})
	for _, path := range []string{"/webhooks/payments/fake", "/webhooks/shipping/fake"} {
		rec := do(h, "POST", path, "", `{}`)
		wantError(t, rec, 400, "invalid_notification")
		if strings.Contains(rec.Body.String(), "rahasia") {
			t.Errorf("%s: detail bocor", path)
		}
	}

	e := newWebhookEnv(t)
	orderID, _, ref, amount := e.newOrder(t, "")
	wantError(t, e.send(ref, amount, "aneh"), 400, "invalid_notification")
	if s := e.status(t, orderID); s != "pending_payment" {
		t.Errorf("status order berubah: %s", s)
	}
	// Refund lewat webhook saat layanan refund tidak dipasang.
	e.pay.Enqueue(payment.Notification{Kind: payment.KindRefund, RefundRef: "x", Status: payment.RefundSucceeded, Raw: []byte(`{}`)})
	wantError(t, e.post(), 404, "not_found")

	s := newShipWebhookEnv(t)
	s.newShipped(t, "TRK1", "shipped")
	if code := s.send("TRK1", "aneh"); code != 400 {
		t.Errorf("status pengiriman aneh: %d", code)
	}

	r := newRefundEnv(t)
	id, _, _, _, _ := r.newOrder(t, "paid")
	r.pay.RefundFn = func(_ context.Context, q payment.RefundRequest) (payment.RefundResult, error) {
		return payment.RefundResult{Status: payment.RefundPending, Reference: q.RefundKey}, nil
	}
	do(r.h, "POST", refundsPath(id), "admin", `{"amount":1000,"reason":"Barang cacat"}`)
	r.pay.Enqueue(payment.Notification{Kind: payment.KindRefund, RefundRef: one[string](t, r.pool, `SELECT provider_reference FROM refunds`), Status: "aneh", Raw: []byte(`{}`)})
	wantError(t, do(r.h, "POST", "/webhooks/payments/"+r.pay.Name(), "", `{}`), 400, "invalid_notification")
}

func TestClerkWebhookUnusableEvent(t *testing.T) {
	m := &mail.Fake{}
	h, wh := clerkRouter(t, m)
	wantError(t, signedClerk(t, h, wh, "msg_1", `bukan json`), 400, "invalid_notification")

	big := httptest.NewRequest("POST", "/webhooks/clerk", strings.NewReader(strings.Repeat("a", 1<<20+1)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, big)
	wantError(t, rec, 400, "invalid_body")

	noEmail := `{"type":"user.created","data":{"first_name":"Budi","email_addresses":[]}}`
	if rec := signedClerk(t, h, wh, "msg_2", noEmail); rec.Code != 200 || len(m.Messages()) != 0 {
		t.Errorf("tanpa email utama: %d, email terkirim %d", rec.Code, len(m.Messages()))
	}
}

type failingSim struct{}

func (failingSim) SimulateNext(context.Context, string, shipping.Status) (shipping.Status, error) {
	return "", errors.New("simulator mati")
}

func TestSimulateProviderError502(t *testing.T) {
	e := newShipWebhookEnv(t)
	id := e.newShipped(t, "TRK1", "shipped")
	h := NewRouter(Deps{Pool: e.pool, Verifier: testVerifier, Shipping: e.ship, Orders: order.NewService(e.pool, nil, 0), ShippingSimulator: failingSim{}})
	wantError(t, do(h, "POST", shipPath(id)+"/simulate-next", "admin", ""), 502, "shipping_provider_error")
}

type failingDirectory struct{ *auth.FakeDirectory }

func (failingDirectory) List(context.Context, int, int) ([]auth.User, int64, error) {
	return nil, 0, errors.New("clerk mati")
}

func TestUsersListDirectoryError502(t *testing.T) {
	h := NewRouter(Deps{Verifier: testVerifier, Users: failingDirectory{&auth.FakeDirectory{}}})
	wantError(t, do(h, "GET", "/api/admin/users", "admin", ""), 502, "directory_error")
}

func TestReturnWithoutPhotosIsEmptyList(t *testing.T) {
	e := newReturnsEnv(t)
	for name, change := range map[string][2]string{
		"array kosong": {`["` + retPhoto + `"]`, `[]`},
		"tanpa field":  {`,"photoUrls":["` + retPhoto + `"]`, ``},
	} {
		orderID, item, _ := e.newOrder(t)
		rec := do(e.h, "POST", submitPath(orderID), "user", strings.Replace(returnBody(item, 1, ""), change[0], change[1], 1))
		if rec.Code != 201 {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
		id := int64(decodeMap(t, rec)["id"].(float64))
		if b := do(e.h, "GET", "/api/returns/"+itoa(id), "user", "").Body.String(); !strings.Contains(b, `"photoUrls":[]`) {
			t.Errorf("%s: %s", name, b)
		}
	}
}
