package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/refund"
	"ecommerce-core/backend/internal/testutil"
)

type refundEnv struct {
	h    http.Handler
	pool *pgxpool.Pool
	pay  *payment.Fake
	mail *mail.Fake
}

func newRefundEnv(t *testing.T) refundEnv {
	t.Helper()
	pool := testutil.NewDB(t)
	m := &mail.Fake{}
	pay := &payment.Fake{}
	orders := order.NewService(pool, nil, 0)
	orders.Mailer = m
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, Orders: orders, Refunds: refund.NewService(pool, pay, m), Payment: pay, StoreURL: storeURL})
	return refundEnv{h, pool, pay, m}
}

// newOrder: dua varian (stok awal 10), item pertama qty 2 (100000), item kedua qty 1 (100000); total 310000.
func (e refundEnv) newOrder(t *testing.T, status string) (id, item1, item2, v1, v2 int64) {
	t.Helper()
	v1 = testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	v2 = testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	id = testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: status, Items: []testutil.ItemOpts{{VariantID: v1, Quantity: 2}, {VariantID: v2, Quantity: 1}}})
	if _, err := e.pool.Exec(context.Background(), `UPDATE payments SET provider=$1 WHERE order_id=$2`, e.pay.Name(), id); err != nil {
		t.Fatal(err)
	}
	item1 = one[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1 AND variant_id=$2`, id, v1)
	item2 = one[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1 AND variant_id=$2`, id, v2)
	return
}

func refundsPath(id int64) string { return "/api/admin/orders/" + itoa(id) + "/refunds" }
func cancelRefundPath(id int64) string {
	return "/api/admin/orders/" + itoa(id) + "/cancel-refund"
}

func TestRefundEndpointsAdminOnly(t *testing.T) {
	e := newRefundEnv(t)
	id, _, _, _, _ := e.newOrder(t, "paid")
	for _, p := range []string{refundsPath(id), cancelRefundPath(id)} {
		if rec := do(e.h, "POST", p, "", `{}`); rec.Code != 401 {
			t.Errorf("%s tanpa token: %d", p, rec.Code)
		}
		if rec := do(e.h, "POST", p, "user", `{}`); rec.Code != 403 {
			t.Errorf("%s user biasa: %d", p, rec.Code)
		}
	}
}

func TestRefundEndpointErrors(t *testing.T) {
	e := newRefundEnv(t)
	id, item1, _, _, _ := e.newOrder(t, "paid")
	cases := []struct {
		name, path, body string
		code             int
		errCode          string
	}{
		{"amount nol", refundsPath(id), `{"amount":0,"reason":"Barang cacat"}`, 400, "validation_error"},
		{"amount negatif", refundsPath(id), `{"amount":-1,"reason":"Barang cacat"}`, 400, "validation_error"},
		{"reason kosong", refundsPath(id), `{"amount":1000,"reason":""}`, 400, "validation_error"},
		{"reason NUL", refundsPath(id), `{"amount":1000,"reason":"ab\u0000cd"}`, 400, "validation_error"},
		{"restock quantity nol", refundsPath(id), `{"amount":1000,"reason":"Barang cacat","restockItems":[{"orderItemId":` + itoa(item1) + `,"quantity":0}]}`, 400, "validation_error"},
		{"restock item asing", refundsPath(id), `{"amount":1000,"reason":"Barang cacat","restockItems":[{"orderItemId":999999,"quantity":1}]}`, 400, "validation_error"},
		{"returnRequestId ditolak", refundsPath(id), `{"amount":1000,"reason":"Barang cacat","returnRequestId":1}`, 400, "invalid_json"},
		{"amount pecahan", refundsPath(id), `{"amount":10.5,"reason":"Barang cacat"}`, 400, "invalid_json"},
		{"melebihi sisa", refundsPath(id), `{"amount":310001,"reason":"Barang cacat"}`, 422, "refund_exceeds_remaining"},
		{"restock melebihi", refundsPath(id), `{"amount":1000,"reason":"Barang cacat","restockItems":[{"orderItemId":` + itoa(item1) + `,"quantity":3}]}`, 422, "restock_exceeds"},
		{"order tidak ada", refundsPath(999999), `{"amount":1000,"reason":"Barang cacat"}`, 404, "not_found"},
		{"id bukan angka", "/api/admin/orders/abc/refunds", `{"amount":1000,"reason":"Barang cacat"}`, 404, ""},
		{"cancel alasan kosong", cancelRefundPath(id), `{"reason":""}`, 400, "validation_error"},
		{"cancel order tidak ada", cancelRefundPath(999999), `{"reason":"Pelanggan membatalkan"}`, 404, "not_found"},
	}
	for _, c := range cases {
		rec := do(e.h, "POST", c.path, "admin", c.body)
		if rec.Code != c.code || (c.errCode != "" && errCode(t, rec) != c.errCode) {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body.String())
		}
	}
	for _, st := range []string{"pending_payment", "cancelled", "refunded"} {
		oid, _, _, _, _ := e.newOrder(t, st)
		if rec := do(e.h, "POST", refundsPath(oid), "admin", `{"amount":1000,"reason":"Barang cacat"}`); rec.Code != 409 || errCode(t, rec) != "invalid_order_state" {
			t.Errorf("order %s: %d %s", st, rec.Code, rec.Body.String())
		}
	}
	if one[int](t, e.pool, `SELECT count(*) FROM refunds`) != 0 || len(e.pay.RefundCalls()) != 0 {
		t.Error("permintaan ditolak tidak boleh membuat refund atau memanggil provider")
	}
}

func TestRefundEndpointPartialThenFull(t *testing.T) {
	e := newRefundEnv(t)
	id, item1, _, v1, _ := e.newOrder(t, "delivered")
	rec := do(e.h, "POST", refundsPath(id), "admin", `{"amount":50000,"reason":"Barang cacat sebagian","restockItems":[{"orderItemId":`+itoa(item1)+`,"quantity":1}]}`)
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	m := decodeMap(t, rec)
	if m["status"] != "succeeded" || m["amount"] != float64(50000) || m["orderId"] != float64(id) || m["reason"] != "Barang cacat sebagian" || m["createdAt"] == nil || m["id"] == nil {
		t.Fatalf("bentuk respons: %v", m)
	}
	if one[int32](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v1) != 9 {
		t.Error("restock satu unit: stok 8 → 9")
	}
	if one[string](t, e.pool, `SELECT status FROM payments WHERE order_id=$1`, id) != "partially_refunded" || one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id) != "delivered" {
		t.Error("refund sebagian: payment partially_refunded, order tetap delivered")
	}
	if rec := do(e.h, "POST", refundsPath(id), "admin", `{"amount":260000,"reason":"Pelunasan refund"}`); rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id) != "refunded" || one[string](t, e.pool, `SELECT status FROM payments WHERE order_id=$1`, id) != "refunded" {
		t.Error("refund penuh: order dan payment refunded")
	}
	// admin melihat sisa 0 dan refund di detail
	d := decodeMap(t, do(e.h, "GET", "/api/admin/orders/"+itoa(id), "admin", ""))
	if d["refundableAmount"] != float64(0) || len(d["refunds"].([]any)) != 2 {
		t.Errorf("detail admin: %v", d)
	}
	if len(e.mail.Messages()) != 2 {
		t.Errorf("email refund: %d", len(e.mail.Messages()))
	}
}

func TestCancelRefundRestocksAll(t *testing.T) {
	e := newRefundEnv(t)
	id, _, _, v1, v2 := e.newOrder(t, "paid")
	rec := do(e.h, "POST", cancelRefundPath(id), "admin", `{"reason":"Pelanggan membatalkan"}`)
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	m := decodeMap(t, rec)
	if m["amount"] != float64(310000) || m["status"] != "succeeded" {
		t.Fatalf("refund penuh: %v", m)
	}
	if one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id) != "refunded" {
		t.Error("order harus refunded")
	}
	if one[int32](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v1) != 10 || one[int32](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v2) != 10 {
		t.Error("stok semua item harus kembali")
	}
	if msgs := e.mail.Messages(); len(msgs) != 1 || !strings.Contains(msgs[0].Subject, "Refund") {
		t.Errorf("email: %+v", msgs)
	}
	// kedua kali: order sudah refunded
	if rec := do(e.h, "POST", cancelRefundPath(id), "admin", `{"reason":"Pelanggan membatalkan"}`); rec.Code != 409 {
		t.Errorf("ulang: %d", rec.Code)
	}
	for _, st := range []string{"shipped", "delivered"} {
		oid, _, _, _, _ := e.newOrder(t, st)
		if rec := do(e.h, "POST", cancelRefundPath(oid), "admin", `{"reason":"Pelanggan membatalkan"}`); rec.Code != 409 || errCode(t, rec) != "invalid_order_state" {
			t.Errorf("%s: %d %s", st, rec.Code, rec.Body.String())
		}
	}
}

func TestRefundWebhookFinalize(t *testing.T) {
	e := newRefundEnv(t)
	e.pay.RefundFn = func(_ context.Context, r payment.RefundRequest) (payment.RefundResult, error) {
		return payment.RefundResult{Reference: "MID-" + r.RefundKey, Status: payment.RefundPending}, nil
	}
	id, item1, _, v1, _ := e.newOrder(t, "paid")
	rec := do(e.h, "POST", refundsPath(id), "admin", `{"amount":100000,"reason":"Barang cacat","restockItems":[{"orderItemId":`+itoa(item1)+`,"quantity":1}]}`)
	if rec.Code != 201 || decodeMap(t, rec)["status"] != "pending" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	refundID := one[int64](t, e.pool, `SELECT id FROM refunds WHERE order_id=$1`, id)
	post := func(n payment.Notification) *httptest.ResponseRecorder {
		e.pay.Enqueue(n)
		return do(e.h, "POST", "/webhooks/payments/"+e.pay.Name(), "", `{}`)
	}
	notif := payment.Notification{Kind: payment.KindRefund, Reference: "x", Status: "succeeded", RefundRef: "MID-refund-" + itoa(refundID), Raw: []byte(`{}`)}
	for i := range 3 { // notifikasi ganda: efek hanya sekali
		if rec := post(notif); rec.Code != 200 {
			t.Fatalf("kirim ke-%d: %d %s", i, rec.Code, rec.Body.String())
		}
	}
	if one[string](t, e.pool, `SELECT status FROM refunds WHERE id=$1`, refundID) != "succeeded" ||
		one[int64](t, e.pool, `SELECT refunded_amount FROM orders WHERE id=$1`, id) != 100000 ||
		one[int32](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v1) != 9 {
		t.Fatal("refund harus succeeded sekali: refunded_amount 100000, stok 9")
	}
	if len(e.mail.Messages()) != 1 {
		t.Errorf("email %d", len(e.mail.Messages()))
	}
	if rec := post(payment.Notification{Kind: payment.KindRefund, Status: "succeeded", RefundRef: "tidak-ada"}); rec.Code != 404 {
		t.Errorf("refund tidak ditemukan: %d", rec.Code)
	}
	if rec := post(payment.Notification{Kind: payment.KindRefund, Status: "bogus", RefundRef: notif.RefundRef}); rec.Code != 400 || errCode(t, rec) != "invalid_notification" {
		t.Errorf("status tak dikenal: %d %s", rec.Code, rec.Body.String())
	}
	// tanpa tanda tangan (antrean kosong) tetap 401
	if rec := do(e.h, "POST", "/webhooks/payments/"+e.pay.Name(), "", `{}`); rec.Code != 401 {
		t.Errorf("tanpa tanda tangan: %d", rec.Code)
	}
}

func TestRefundWebhookFailedKeepsRemaining(t *testing.T) {
	e := newRefundEnv(t)
	e.pay.RefundFn = func(_ context.Context, r payment.RefundRequest) (payment.RefundResult, error) {
		return payment.RefundResult{Reference: "MID-" + r.RefundKey, Status: payment.RefundPending}, nil
	}
	id, _, _, _, _ := e.newOrder(t, "paid")
	do(e.h, "POST", refundsPath(id), "admin", `{"amount":310000,"reason":"Barang cacat"}`)
	refundID := one[int64](t, e.pool, `SELECT id FROM refunds WHERE order_id=$1`, id)
	e.pay.Enqueue(payment.Notification{Kind: payment.KindRefund, Status: "failed", RefundRef: "MID-refund-" + itoa(refundID)})
	if rec := do(e.h, "POST", "/webhooks/payments/"+e.pay.Name(), "", `{}`); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	if one[string](t, e.pool, `SELECT status FROM refunds WHERE id=$1`, refundID) != "failed" || one[int64](t, e.pool, `SELECT refunded_amount FROM orders WHERE id=$1`, id) != 0 {
		t.Error("refund failed tidak mengubah order")
	}
	if rec := do(e.h, "POST", refundsPath(id), "admin", `{"amount":310000,"reason":"Coba lagi"}`); rec.Code != 201 {
		t.Errorf("sisa harus kembali: %d %s", rec.Code, rec.Body.String())
	}
}
