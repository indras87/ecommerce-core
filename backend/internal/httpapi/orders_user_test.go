package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/testutil"
)

var userOrdersNow = time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC)

type userOrdersEnv struct {
	h    http.Handler
	pool *pgxpool.Pool
}

func newUserOrdersEnv(t *testing.T) userOrdersEnv {
	t.Helper()
	pool := testutil.NewDB(t)
	orders := order.NewService(pool, func() time.Time { return userOrdersNow }, 0)
	orders.ReturnWindowDays = 7
	verifier := auth.Fake{"user": {UserID: "u1", Email: "u@x.id"}, "other": {UserID: "u2", Email: "o@x.id"}}
	return userOrdersEnv{NewRouter(Deps{Pool: pool, Verifier: verifier, Orders: orders}), pool}
}

func (e userOrdersEnv) newOrder(t *testing.T, userID, status string) int64 {
	t.Helper()
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
	return testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{UserID: userID, Status: status, Items: []testutil.ItemOpts{{VariantID: v, Quantity: 2}}})
}

func (e userOrdersEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (e userOrdersEnv) view(t *testing.T, id int64) map[string]any {
	t.Helper()
	rec := do(e.h, "GET", "/api/orders/"+itoa(id), "user", "")
	if rec.Code != 200 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	return decodeMap(t, rec)
}

func TestUserOrdersRequireLogin(t *testing.T) {
	e := newUserOrdersEnv(t)
	id := e.newOrder(t, "u1", "pending_payment")
	for _, path := range []string{"/api/orders", "/api/orders/" + itoa(id), "/api/orders/" + itoa(id) + "/payment"} {
		if rec := do(e.h, "GET", path, "", ""); rec.Code != 401 {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
}

func TestUserOrdersOwnership404(t *testing.T) {
	e := newUserOrdersEnv(t)
	mine := e.newOrder(t, "u1", "pending_payment")
	theirs := e.newOrder(t, "u2", "pending_payment")

	for _, path := range []string{"/api/orders/" + itoa(theirs), "/api/orders/" + itoa(theirs) + "/payment", "/api/orders/999999", "/api/orders/abc", "/api/orders/0/payment"} {
		if rec := do(e.h, "GET", path, "user", ""); rec.Code != 404 || errCode(t, rec) != "not_found" {
			t.Errorf("%s: %d %q", path, rec.Code, rec.Body.String())
		}
	}
	if rec := do(e.h, "GET", "/api/orders/"+itoa(mine), "user", ""); rec.Code != 200 {
		t.Errorf("order sendiri: %d", rec.Code)
	}
	if rec := do(e.h, "GET", "/api/orders/"+itoa(theirs), "other", ""); rec.Code != 200 {
		t.Errorf("pemilik sebenarnya: %d", rec.Code)
	}
	list := decodeMap(t, do(e.h, "GET", "/api/orders", "user", ""))
	items := list["items"].([]any)
	if list["total"] != float64(1) || len(items) != 1 || items[0].(map[string]any)["id"] != float64(mine) {
		t.Errorf("daftar user A harus hanya order A: %v", list)
	}
}

func TestUserOrdersListNewestFirstAndPaged(t *testing.T) {
	e := newUserOrdersEnv(t)
	if rec := do(e.h, "GET", "/api/orders", "user", ""); rec.Code != 200 || rec.Body.String() != "{\"items\":[],\"total\":0}\n" {
		t.Fatalf("kosong: %d %q", rec.Code, rec.Body.String())
	}
	a := e.newOrder(t, "u1", "pending_payment")
	b := e.newOrder(t, "u1", "paid")
	c := e.newOrder(t, "u1", "paid")
	e.exec(t, `UPDATE orders SET created_at = now() - interval '2 days' WHERE id=$1`, a)
	e.exec(t, `UPDATE orders SET created_at = now() - interval '1 day' WHERE id=$1`, b)

	got := decodeMap(t, do(e.h, "GET", "/api/orders", "user", ""))
	ids := []float64{}
	for _, it := range got["items"].([]any) {
		ids = append(ids, it.(map[string]any)["id"].(float64))
	}
	if got["total"] != float64(3) || len(ids) != 3 || ids[0] != float64(c) || ids[1] != float64(b) || ids[2] != float64(a) {
		t.Fatalf("urutan terbaru dulu: %v", got)
	}
	first := got["items"].([]any)[0].(map[string]any)
	if first["itemCount"] != float64(2) || first["status"] != "paid" || first["total"] == nil || first["createdAt"] == nil {
		t.Errorf("baris ringkas: %v", first)
	}
	page := decodeMap(t, do(e.h, "GET", "/api/orders?limit=1&offset=1", "user", ""))
	if page["total"] != float64(3) || len(page["items"].([]any)) != 1 || page["items"].([]any)[0].(map[string]any)["id"] != float64(b) {
		t.Errorf("halaman: %v", page)
	}
	if rec := do(e.h, "GET", "/api/orders?limit=0", "user", ""); rec.Code != 400 {
		t.Errorf("limit 0: %d", rec.Code)
	}
	for off, want := range map[string]func(int) bool{
		"2147483648": func(c int) bool { return c == 400 }, "4294967296": func(c int) bool { return c == 400 },
		"2147483647": func(c int) bool { return c == 200 },
	} {
		rec := do(e.h, "GET", "/api/orders?offset="+off, "user", "")
		if !want(rec.Code) || (rec.Code == 400 && errCode(t, rec) != "invalid_pagination") {
			t.Errorf("offset=%s: %d %s", off, rec.Code, rec.Body.String())
		}
	}
}

func TestReturnEligibleBoundary(t *testing.T) {
	e := newUserOrdersEnv(t)
	window := 7 * 24 * time.Hour
	cases := []struct {
		name        string
		deliveredAt time.Time
		want        bool
	}{
		{"tepat 7 hari", userOrdersNow.Add(-window), true},
		{"7 hari lewat 1 detik", userOrdersNow.Add(-window - time.Second), false},
		{"7 hari kurang 1 detik", userOrdersNow.Add(-window + time.Second), true},
		{"baru saja", userOrdersNow, true},
	}
	for _, c := range cases {
		id := e.newOrder(t, "u1", "delivered")
		e.exec(t, `UPDATE orders SET delivered_at=$2 WHERE id=$1`, id, c.deliveredAt)
		v := e.view(t, id)
		wantDeadline := c.deliveredAt.Add(window).UTC().Format(time.RFC3339)
		if v["returnEligible"] != c.want || v["returnDeadline"] != wantDeadline {
			t.Errorf("%s: eligible %v deadline %v (harus %v %s)", c.name, v["returnEligible"], v["returnDeadline"], c.want, wantDeadline)
		}
	}

	// retur aktif menutup kelayakan; retur ditolak tidak
	id := e.newOrder(t, "u1", "delivered")
	e.exec(t, `UPDATE orders SET delivered_at=$2 WHERE id=$1`, id, userOrdersNow)
	e.exec(t, `INSERT INTO return_requests (order_id, user_id, status, reason, description) VALUES ($1,'u1','rejected','other','deskripsi cukup panjang')`, id)
	if v := e.view(t, id); v["returnEligible"] != true {
		t.Error("retur ditolak tidak boleh menutup kelayakan")
	}
	e.exec(t, `INSERT INTO return_requests (order_id, user_id, status, reason, description) VALUES ($1,'u1','requested','other','deskripsi cukup panjang')`, id)
	v := e.view(t, id)
	if v["returnEligible"] != false || len(v["returns"].([]any)) != 2 {
		t.Errorf("retur aktif: %v", v)
	}

	// bukan delivered: tidak layak; belum delivered: tanpa deadline
	paid := e.newOrder(t, "u1", "paid")
	if v := e.view(t, paid); v["returnEligible"] != false || v["returnDeadline"] != nil || v["deliveredAt"] != nil {
		t.Errorf("order paid: %v", v)
	}
	refunded := e.newOrder(t, "u1", "refunded")
	e.exec(t, `UPDATE orders SET delivered_at=$2 WHERE id=$1`, refunded, userOrdersNow)
	if v := e.view(t, refunded); v["returnEligible"] != false {
		t.Errorf("order refunded tidak boleh layak retur: %v", v)
	}
}

func TestUserOrderViewContent(t *testing.T) {
	e := newUserOrdersEnv(t)
	id := e.newOrder(t, "u1", "delivered")
	e.exec(t, `UPDATE orders SET delivered_at=$2 WHERE id=$1`, id, userOrdersNow)
	e.exec(t, `INSERT INTO shipments (order_id, provider, courier, service, cost, tracking_number, status) VALUES ($1,'dummy','DUMMY','REG',10000,'DMY1','delivered')`, id)
	e.exec(t, `INSERT INTO refunds (order_id, payment_id, amount, reason, status, admin_user_id)
		SELECT $1, id, 5000, 'Barang cacat', 'succeeded', 'a1' FROM payments WHERE order_id=$1`, id)
	// urutan sisip sengaja dibalik terhadap created_at: timeline harus naik menurut waktu
	e.exec(t, `INSERT INTO order_events (order_id, event_type, data, created_at) VALUES ($1,'order_delivered','{"k":1}', now() - interval '1 hour')`, id)
	e.exec(t, `INSERT INTO order_events (order_id, event_type, created_at) VALUES ($1,'order_created', now() - interval '3 hours')`, id)
	e.exec(t, `INSERT INTO order_events (order_id, event_type, created_at) VALUES ($1,'payment_paid', now() - interval '2 hours')`, id)

	v := e.view(t, id)
	items := v["items"].([]any)
	it := items[0].(map[string]any)
	if v["status"] != "delivered" || len(items) != 1 || it["quantity"] != float64(2) || it["sku"] == "" || it["price"] == nil {
		t.Errorf("item: %v", v)
	}
	if v["address"].(map[string]any)["recipientName"] != "Budi Santoso" || v["address"].(map[string]any)["postalCode"] != "10310" {
		t.Errorf("alamat: %v", v["address"])
	}
	if sh := v["shipment"].(map[string]any); sh["trackingNumber"] != "DMY1" || sh["status"] != "delivered" || sh["courier"] != "DUMMY" {
		t.Errorf("shipment: %v", sh)
	}
	if rf := v["refunds"].([]any); len(rf) != 1 || rf[0].(map[string]any)["amount"] != float64(5000) || rf[0].(map[string]any)["status"] != "succeeded" {
		t.Errorf("refunds: %v", rf)
	}
	var types []string
	for _, ev := range v["events"].([]any) {
		types = append(types, ev.(map[string]any)["type"].(string))
	}
	if len(types) != 3 || types[0] != "order_created" || types[1] != "payment_paid" || types[2] != "order_delivered" {
		t.Errorf("timeline harus naik menurut waktu: %v", types)
	}
	if d := v["events"].([]any)[2].(map[string]any)["data"].(map[string]any); d["k"] != float64(1) {
		t.Errorf("data event: %v", d)
	}
	if v["events"].([]any)[0].(map[string]any)["data"] == nil {
		t.Error("data event kosong harus {}")
	}
}

func TestUserOrderNoShipmentIsNull(t *testing.T) {
	e := newUserOrdersEnv(t)
	v := e.view(t, e.newOrder(t, "u1", "pending_payment"))
	if v["shipment"] != nil || v["voucherCode"] != nil || len(v["refunds"].([]any)) != 0 || len(v["returns"].([]any)) != 0 {
		t.Errorf("%v", v)
	}
}

func TestUserOrderRedirectURLOnlyWhilePending(t *testing.T) {
	e := newUserOrdersEnv(t)
	id := e.newOrder(t, "u1", "pending_payment")
	e.exec(t, `UPDATE payments SET redirect_url='https://pay.example/x' WHERE order_id=$1`, id)

	payURL := func() any {
		rec := do(e.h, "GET", "/api/orders/"+itoa(id)+"/payment", "user", "")
		if rec.Code != 200 {
			t.Fatalf("%d %q", rec.Code, rec.Body.String())
		}
		m := decodeMap(t, rec)
		if m["orderId"] != float64(id) || m["amount"] == nil || m["expiresAt"] == nil {
			t.Errorf("payment: %v", m)
		}
		if viewURL := e.view(t, id)["payment"].(map[string]any)["redirectUrl"]; viewURL != m["redirectUrl"] {
			t.Errorf("redirectUrl di detail %v dan di payment %v harus sama", viewURL, m["redirectUrl"])
		}
		return m["redirectUrl"]
	}
	if got := payURL(); got != "https://pay.example/x" {
		t.Fatalf("pending: %v", got)
	}
	for _, st := range []string{"paid", "failed", "expired"} {
		e.exec(t, `UPDATE payments SET status=$2 WHERE order_id=$1`, id, st)
		if got := payURL(); got != nil {
			t.Errorf("%s: redirectUrl harus null, dapat %v", st, got)
		}
	}
}

func TestUserOrderPaymentJSONShape(t *testing.T) {
	e := newUserOrdersEnv(t)
	id := e.newOrder(t, "u1", "pending_payment")
	rec := do(e.h, "GET", "/api/orders/"+itoa(id)+"/payment", "user", "")
	var m map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil || len(m) != 5 {
		t.Fatalf("kunci respons: %v %q", err, rec.Body.String())
	}
	if string(m["redirectUrl"]) != "null" || string(m["status"]) != `"pending"` {
		t.Errorf("%q", rec.Body.String())
	}
}
