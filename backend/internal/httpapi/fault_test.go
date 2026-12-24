package httpapi

import (
	"context"
	"maps"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	svix "github.com/svix/svix-webhooks/go"

	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/testutil"
)

// Tes di berkas ini menggagalkan setiap query database satu per satu, termasuk begin dan commit.
// Aturannya: jawaban harus 500 generik dan isi database tidak berubah sama sekali.

func allOrNothing(t *testing.T, pool *pgxpool.Pool, want int, call func() *httptest.ResponseRecorder) {
	t.Helper()
	before := testutil.Snapshot(t, pool)
	var rec *httptest.ResponseRecorder
	testutil.EveryQueryFails(t, pool, func() { rec = call() }, func(n int) {
		t.Helper()
		if rec.Code != 500 || errCode(t, rec) != "internal_error" {
			t.Errorf("query ke-%d gagal: %d %q", n, rec.Code, rec.Body.String())
		}
		if after := testutil.Snapshot(t, pool); !maps.Equal(before, after) {
			t.Fatalf("query ke-%d gagal tetapi database berubah: %s", n, diffTables(before, after))
		}
	})
	if rec.Code != want {
		t.Fatalf("tanpa gangguan: %d %q, want %d", rec.Code, rec.Body.String(), want)
	}
}

func diffTables(a, b map[string]string) (out string) {
	for k := range a {
		if a[k] != b[k] {
			out += "\n" + k + "\n  sebelum: " + a[k] + "\n  sesudah: " + b[k]
		}
	}
	return out
}

func TestEveryQueryFailsCatalogAndSettings(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	pid, vids := createKaos(t, h)
	orderID := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{Status: "paid", Items: []testutil.ItemOpts{{VariantID: vids[0], Quantity: 1}}})
	testutil.MakeReturn(t, pool, orderID, "requested")
	voucherID := testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "ADA"})
	if rec := do(h, "POST", "/api/admin/banners", "admin", bodyBanner); rec.Code != 201 {
		t.Fatal(rec.Body.String())
	}
	catID := one[int64](t, pool, `SELECT id FROM categories`)
	v1, p1 := itoa(vids[0]), itoa(pid)

	for _, c := range []struct {
		method, path, token, body string
		want                      int
	}{
		{"GET", "/api/categories", "", "", 200},
		{"GET", "/api/wishlist", "user", "", 200},
		{"GET", "/api/wishlist/" + p1, "user", "", 200},
		{"GET", "/api/admin/audit", "admin", "", 200},
		{"GET", "/api/admin/orders/export", "admin", "", 200},
		{"GET", "/api/addresses", "user", "", 200},
		{"GET", "/api/products?q=kaos&category=kaos", "", "", 200},
		{"GET", "/api/products/" + p1, "", "", 200},
		{"GET", "/api/banners", "", "", 200},
		{"POST", "/api/cart/validate", "", `{"items":[{"variantId":` + v1 + `,"quantity":1}]}`, 200},
		{"POST", "/api/vouchers/check", "user", `{"code":"ADA","items":[{"variantId":` + v1 + `,"quantity":1}],"shippingCost":0}`, 200},
		{"GET", "/api/admin/products", "admin", "", 200},
		{"GET", "/api/admin/products/" + p1, "admin", "", 200},
		{"GET", "/api/admin/inventory/variants?q=k", "admin", "", 200},
		{"GET", "/api/admin/inventory/low-stock", "admin", "", 200},
		{"GET", "/api/admin/inventory/movements?variantId=" + v1, "admin", "", 200},
		{"GET", "/api/admin/vouchers", "admin", "", 200},
		{"GET", "/api/admin/vouchers/" + itoa(voucherID), "admin", "", 200},
		{"GET", "/api/admin/banners", "admin", "", 200},
		{"GET", "/api/admin/banners/1", "admin", "", 200},
		{"GET", "/api/admin/dashboard", "admin", "", 200},
		{"GET", "/api/admin/counts", "admin", "", 200},
		{"GET", "/api/admin/stats/orders-chart", "admin", "", 200},

		{"POST", "/api/admin/categories", "admin", `{"name":"Celana","slug":"celana"}`, 201},
		{"PUT", "/api/admin/categories/" + itoa(catID), "admin", `{"name":"Kaos Baru","slug":"kaos"}`, 200},
		{"POST", "/api/admin/products/" + p1 + "/variants", "admin", `{"sku":"KP-L-BLK","size":"l","color":"black","price":1000,"stock":3}`, 201},
		{"PUT", "/api/admin/variants/" + v1, "admin", `{"sku":"KP-M-BARU","price":2000}`, 200},
		{"PUT", "/api/admin/products/" + p1, "admin", bodyProduct, 200},
		{"POST", "/api/admin/inventory/variants/" + v1 + "/adjust", "admin", `{"delta":2,"note":"Hitung ulang"}`, 200},
		{"POST", "/api/admin/vouchers", "admin", bodyVoucher, 201},
		{"PUT", "/api/admin/vouchers/" + itoa(voucherID), "admin", `{"type":"fixed","value":500,"minSubtotal":0,"startsAt":"2030-01-01T00:00:00Z","endsAt":"2030-02-01T00:00:00Z","isActive":false}`, 200},
		{"PUT", "/api/admin/banners/1", "admin", bodyBanner, 200},
		{"POST", "/api/admin/products", "admin", `{"name":"Topi","shortDescription":"Topi","description":"Topi katun","categorySlug":"kaos","weightGrams":200,"images":{"black":"https://res.cloudinary.com/demo/image/upload/a.jpg"},"photos":[],"variants":[` + bodyVariant + `]}`, 201},

		{"PUT", "/api/wishlist/" + p1, "user", "", 204},
		{"DELETE", "/api/wishlist/" + p1, "user", "", 204},

		{"DELETE", "/api/admin/banners/1", "admin", "", 204},
		{"DELETE", "/api/admin/vouchers/" + itoa(voucherID), "admin", "", 204},
		{"DELETE", "/api/admin/variants/" + v1, "admin", "", 204},
		{"DELETE", "/api/admin/products/" + p1, "admin", "", 204},
	} {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			if c.method == "PUT" && (strings.Contains(c.path, "/vouchers/") || strings.Contains(c.path, "/banners/")) {
				// Satu perintah tulis lalu baca ulang tanpa transaksi. Bila baca ulang gagal, perubahan sudah
				// tersimpan; aman karena PUT boleh diulang dengan hasil yang sama.
				var rec *httptest.ResponseRecorder
				testutil.EveryQueryFails(t, pool, func() { rec = do(h, c.method, c.path, c.token, c.body) }, func(int) { wantError(t, rec, 500, "internal_error") })
				if rec.Code != c.want {
					t.Errorf("%d %q", rec.Code, rec.Body.String())
				}
				return
			}
			allOrNothing(t, pool, c.want, func() *httptest.ResponseRecorder { return do(h, c.method, c.path, c.token, c.body) })
		})
	}
}

func TestEveryQueryFailsOrdersAndReturns(t *testing.T) {
	e := newReturnsEnv(t)
	orderID, item, _ := e.newOrder(t)
	run := func(name, method, path, token, body string, want int) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			allOrNothing(t, e.pool, want, func() *httptest.ResponseRecorder { return do(e.h, method, path, token, body) })
		})
	}
	o := "/api/orders/" + itoa(orderID)
	run("daftar order", "GET", "/api/orders", "user", "", 200)
	run("detail order", "GET", o, "user", "", 200)
	run("status bayar", "GET", o+"/payment", "user", "", 200)
	run("daftar order admin", "GET", "/api/admin/orders?q=u1&status=delivered", "admin", "", 200)
	run("detail order admin", "GET", "/api/admin/orders/"+itoa(orderID), "admin", "", 200)
	run("beri ulasan", "PUT", o+"/reviews", "user", `{"items":[{"orderItemId":`+itoa(item)+`,"rating":4,"body":"Bagus","photoUrls":["`+retPhoto+`"]}]}`, 200)
	pid := itoa(one[int64](t, e.pool, `SELECT product_id FROM product_reviews`))
	ulasan := "/api/admin/reviews/" + itoa(one[int64](t, e.pool, `SELECT id FROM product_reviews`))
	run("daftar ulasan produk", "GET", "/api/products/"+pid+"/reviews", "", "", 200)
	run("detail produk dengan ulasan", "GET", "/api/products/"+pid, "", "", 200)
	run("daftar ulasan admin", "GET", "/api/admin/reviews", "admin", "", 200)
	run("detail ulasan admin", "GET", ulasan, "admin", "", 200)
	run("balas ulasan", "PUT", ulasan+"/reply", "admin", `{"reply":"Terima kasih"}`, 200)
	run("sembunyikan ulasan", "POST", ulasan+"/hide", "admin", "", 200)
	run("tampilkan ulasan", "POST", ulasan+"/show", "admin", "", 200)
	run("ajukan retur", "POST", submitPath(orderID), "user", returnBody(item, 1, ""), 201)
	id := one[int64](t, e.pool, `SELECT id FROM return_requests`)
	r := "/api/returns/" + itoa(id)
	run("daftar retur", "GET", "/api/returns", "user", "", 200)
	run("detail retur", "GET", r, "user", "", 200)
	run("daftar retur admin", "GET", "/api/admin/returns", "admin", "", 200)
	run("detail retur admin", "GET", adminReturn(id, ""), "admin", "", 200)
	run("detail order dengan retur", "GET", o, "user", "", 200)
	run("setujui retur", "POST", adminReturn(id, "/approve"), "admin", `{"note":"Silakan kirim"}`, 200)
	run("kirim balik", "POST", r+"/ship-back", "user", `{"courier":"JNE","trackingNumber":"JNE123456"}`, 200)
	ri := one[int64](t, e.pool, `SELECT id FROM return_request_items`)
	run("terima retur", "POST", adminReturn(id, "/receive"), "admin", `{"items":[{"returnItemId":`+itoa(ri)+`,"restock":true}]}`, 200)

	second, _, _ := e.submitted(t)
	run("tolak retur", "POST", adminReturn(second, "/reject"), "admin", `{"note":"Sudah dipakai"}`, 200)
	third, _, _ := e.submitted(t)
	run("batalkan retur", "POST", "/api/returns/"+itoa(third)+"/cancel", "user", "", 200)
}

func TestEveryQueryFailsPaymentWebhook(t *testing.T) {
	e := newWebhookEnv(t)
	for _, c := range []struct{ name, voucher, status, orderStatus string }{
		{"lunas", "HEMAT1", payment.StatusPaid, "paid"},
		{"gagal bayar", "HEMAT2", payment.StatusFailed, "cancelled"},
		{"kedaluwarsa", "HEMAT3", payment.StatusExpired, "cancelled"},
	} {
		t.Run(c.name, func(t *testing.T) {
			orderID, _, ref, amount := e.newOrder(t, c.voucher)
			mails := len(e.mail.Messages())
			allOrNothing(t, e.pool, 200, func() *httptest.ResponseRecorder {
				if len(e.mail.Messages()) != mails {
					t.Error("email terkirim padahal transaksi gagal")
				}
				return e.send(ref, amount, c.status)
			})
			if s := e.status(t, orderID); s != c.orderStatus {
				t.Errorf("status order %q, want %q", s, c.orderStatus)
			}
		})
	}
}

func TestEveryQueryFailsShippingWebhook(t *testing.T) {
	e := newShipWebhookEnv(t)
	id := e.newShipped(t, "TRK1", "shipped")
	for _, st := range []shipping.Status{shipping.StatusInTransit, shipping.StatusDelivered} {
		t.Run(string(st), func(t *testing.T) {
			allOrNothing(t, e.pool, 200, func() *httptest.ResponseRecorder {
				e.ship.Enqueue(shipping.Notification{TrackingNumber: "TRK1", Status: st, Raw: []byte(`{}`)})
				return do(e.h, "POST", "/webhooks/shipping/"+e.ship.Name(), "", `{}`)
			})
		})
	}
	if s := one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id); s != "delivered" {
		t.Errorf("status order %q", s)
	}
}

func TestEveryQueryFailsShipment(t *testing.T) {
	e := newShipmentEnv(t, true)
	id := e.newOrder(t, "paid")
	allOrNothing(t, e.pool, 201, func() *httptest.ResponseRecorder { return do(e.h, "POST", shipPath(id), "admin", "") })
	if s := one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id); s != "shipped" {
		t.Errorf("status order %q", s)
	}
}

func TestEveryQueryFailsClerkWebhook(t *testing.T) {
	m := &mail.Fake{}
	wh, err := svix.NewWebhook(clerkSecret)
	if err != nil {
		t.Fatal(err)
	}
	pool := testutil.NewDB(t)
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, ClerkWebhook: wh, Mailer: m})
	allOrNothing(t, pool, 200, func() *httptest.ResponseRecorder { return signedClerk(t, h, wh, "msg_1", userCreated) })
	if len(m.Messages()) != 1 {
		t.Errorf("email selamat datang: %d, want 1", len(m.Messages()))
	}
}

// Checkout memanggil provider pembayaran di antara dua penyimpanan. Bila database gagal sebelum provider,
// tidak ada yang tersimpan; bila gagal sesudahnya, order dibatalkan serta stok dan voucher kembali.
func TestEveryQueryFailsCheckout(t *testing.T) {
	e := newCheckoutEnv(t)
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
	voucherID := testutil.MakeVoucher(t, e.pool, testutil.VoucherOpts{Code: "HEMAT", UsageLimit: 100})
	var rec *httptest.ResponseRecorder
	testutil.EveryQueryFails(t, e.pool, func() {
		rec = do(e.h, "POST", "/api/checkout", "user", checkoutBody(`[`+line(v, 2)+`]`, "HEMAT"))
	}, func(n int) {
		if rec.Code != 500 && rec.Code != 502 {
			t.Errorf("query ke-%d gagal: %d %q", n, rec.Code, rec.Body.String())
		}
		if s := one[int32](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v); s != 5 {
			t.Fatalf("query ke-%d gagal: stok %d, want 5", n, s)
		}
		if u := one[int64](t, e.pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NULL AND voucher_id=$1`, voucherID); u != 0 {
			t.Fatalf("query ke-%d gagal: voucher terpakai %d", n, u)
		}
		if c := one[int64](t, e.pool, `SELECT count(*) FROM orders WHERE status <> 'cancelled'`); c != 0 {
			t.Fatalf("query ke-%d gagal: ada order menggantung", n)
		}
	})
	if rec.Code != 201 {
		t.Fatalf("tanpa gangguan: %d %q", rec.Code, rec.Body.String())
	}
}

// Refund dicatat dulu, lalu provider dipanggil, lalu hasilnya disimpan. Bila penyimpanan hasil gagal,
// refund harus tetap pending: uang mungkin sudah berpindah sehingga nominalnya tidak boleh bisa direfund lagi.
func TestEveryQueryFailsRefund(t *testing.T) {
	for _, path := range []func(int64) string{refundsPath, cancelRefundPath} {
		e := newRefundEnv(t)
		var id, item int64
		var rec *httptest.ResponseRecorder
		calls := 0
		fresh := func() { id, item, _, _, _ = e.newOrder(t, "paid"); calls = len(e.pay.RefundCalls()) }
		fresh()
		testutil.EveryQueryFails(t, e.pool, func() {
			body := `{"amount":1000,"reason":"Barang cacat","restockItems":[{"orderItemId":` + itoa(item) + `,"quantity":1}]}`
			if path(1) == cancelRefundPath(1) {
				body = `{"reason":"Stok habis"}`
			}
			rec = do(e.h, "POST", path(id), "admin", body)
		}, func(n int) {
			if rec.Code != 500 {
				t.Errorf("query ke-%d gagal: %d %q", n, rec.Code, rec.Body.String())
			}
			asked := len(e.pay.RefundCalls()) > calls
			pending := one[int64](t, e.pool, `SELECT count(*) FROM refunds WHERE order_id=$1 AND status='pending'`, id)
			total := one[int64](t, e.pool, `SELECT count(*) FROM refunds WHERE order_id=$1`, id)
			if asked && (pending != 1 || total != 1) || !asked && total != 0 {
				t.Fatalf("query ke-%d gagal: provider dipanggil=%v, refund pending=%d total=%d", n, asked, pending, total)
			}
			if r := one[int64](t, e.pool, `SELECT refunded_amount FROM orders WHERE id=$1`, id); r != 0 {
				t.Fatalf("query ke-%d gagal: refunded_amount %d", n, r)
			}
			if asked {
				fresh()
			}
		})
		if rec.Code != 201 && rec.Code != 200 {
			t.Fatalf("tanpa gangguan: %d %q", rec.Code, rec.Body.String())
		}
	}
}

func TestEveryQueryFailsRefundWebhook(t *testing.T) {
	e := newRefundEnv(t)
	id, item, _, v1, _ := e.newOrder(t, "paid")
	e.pay.RefundFn = func(_ context.Context, r payment.RefundRequest) (payment.RefundResult, error) {
		return payment.RefundResult{Status: payment.RefundPending, Reference: r.RefundKey}, nil
	}
	if rec := do(e.h, "POST", refundsPath(id), "admin", `{"amount":310000,"reason":"Barang cacat","restockItems":[{"orderItemId":`+itoa(item)+`,"quantity":2}]}`); rec.Code >= 300 {
		t.Fatal(rec.Body.String())
	}
	ref := one[string](t, e.pool, `SELECT provider_reference FROM refunds`)
	stock := one[int32](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v1)
	allOrNothing(t, e.pool, 200, func() *httptest.ResponseRecorder {
		e.pay.Enqueue(payment.Notification{Kind: payment.KindRefund, RefundRef: ref, Status: payment.RefundSucceeded, Raw: []byte(`{}`)})
		return do(e.h, "POST", "/webhooks/payments/"+e.pay.Name(), "", `{}`)
	})
	if s := one[int32](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v1); s != stock+2 {
		t.Errorf("stok %d, want %d", s, stock+2)
	}
}
