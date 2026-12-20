package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/testutil"
)

type adminOrdersEnv struct {
	h    http.Handler
	pool *pgxpool.Pool
}

func newAdminOrdersEnv(t *testing.T) adminOrdersEnv {
	t.Helper()
	pool := testutil.NewDB(t)
	orders := order.NewService(pool, func() time.Time { return time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC) }, 0)
	return adminOrdersEnv{NewRouter(Deps{Pool: pool, Verifier: testVerifier, Orders: orders}), pool}
}

func (e adminOrdersEnv) newOrder(t *testing.T, userID, status, email string) int64 {
	t.Helper()
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	id := testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{UserID: userID, Status: status, Items: []testutil.ItemOpts{{VariantID: v, Quantity: 2}}})
	e.exec(t, `UPDATE orders SET customer_email=$2, customer_name='Budi' WHERE id=$1`, id, email)
	return id
}

func (e adminOrdersEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func listIDs(t *testing.T, h http.Handler, path string) (ids []float64, total float64) {
	t.Helper()
	rec := do(h, "GET", path, "admin", "")
	if rec.Code != 200 {
		t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
	}
	got := decodeMap(t, rec)
	for _, it := range got["items"].([]any) {
		ids = append(ids, it.(map[string]any)["id"].(float64))
	}
	return ids, got["total"].(float64)
}

func TestAdminOrdersAuth(t *testing.T) {
	e := newAdminOrdersEnv(t)
	id := e.newOrder(t, "u1", "paid", "a@x.id")
	for _, path := range []string{"/api/admin/orders", "/api/admin/orders/" + itoa(id)} {
		if rec := do(e.h, "GET", path, "", ""); rec.Code != 401 {
			t.Errorf("%s tanpa login: %d", path, rec.Code)
		}
		if rec := do(e.h, "GET", path, "user", ""); rec.Code != 403 {
			t.Errorf("%s non-admin: %d", path, rec.Code)
		}
	}
}

func TestAdminOrdersFilter(t *testing.T) {
	e := newAdminOrdersEnv(t)
	a := e.newOrder(t, "u1", "pending_payment", "ani@x.id")
	b := e.newOrder(t, "u2", "paid", "budi@x.id")
	c := e.newOrder(t, "u3", "paid", "citra@x.id")
	e.exec(t, `UPDATE orders SET created_at = now() - interval '2 days' WHERE id=$1`, a)

	if ids, total := listIDs(t, e.h, "/api/admin/orders"); total != 3 || len(ids) != 3 || ids[0] != float64(c) || ids[2] != float64(a) {
		t.Errorf("semua order, terbaru dulu: %v %v", ids, total)
	}
	if ids, total := listIDs(t, e.h, "/api/admin/orders?status=paid"); total != 2 || len(ids) != 2 {
		t.Errorf("status=paid: %v %v", ids, total)
	}
	if ids, total := listIDs(t, e.h, "/api/admin/orders?status=pending_payment"); total != 1 || ids[0] != float64(a) {
		t.Errorf("status=pending_payment: %v %v", ids, total)
	}
	if ids, total := listIDs(t, e.h, "/api/admin/orders?status=shipped"); total != 0 || len(ids) != 0 {
		t.Errorf("status tanpa order: %v %v", ids, total)
	}
	if rec := do(e.h, "GET", "/api/admin/orders?status=bogus", "admin", ""); rec.Code != 400 || errCode(t, rec) != "validation_error" {
		t.Errorf("status tidak valid: %d %s", rec.Code, rec.Body.String())
	}
	// Pencarian email (tidak peka huruf besar/kecil) dan id persis.
	if ids, total := listIDs(t, e.h, "/api/admin/orders?q=BUDI"); total != 1 || ids[0] != float64(b) {
		t.Errorf("q email: %v %v", ids, total)
	}
	if ids, total := listIDs(t, e.h, "/api/admin/orders?q="+itoa(c)); total != 1 || ids[0] != float64(c) {
		t.Errorf("q id: %v %v", ids, total)
	}
	if _, total := listIDs(t, e.h, "/api/admin/orders?q=99999999999999999999"); total != 0 {
		t.Errorf("q angka meluap harus kosong: %v", total)
	}
	// % dan _ diperlakukan literal; status dan q digabung.
	if _, total := listIDs(t, e.h, "/api/admin/orders?q=%25"); total != 0 {
		t.Errorf("q=%% harus literal: %v", total)
	}
	if _, total := listIDs(t, e.h, "/api/admin/orders?q=b_di"); total != 0 {
		t.Errorf("q=b_di harus literal: %v", total)
	}
	if ids, total := listIDs(t, e.h, "/api/admin/orders?q=x.id&status=paid&limit=1&offset=1"); total != 2 || len(ids) != 1 || ids[0] != float64(b) {
		t.Errorf("gabungan + halaman: %v %v", ids, total)
	}
	// Angka juga mencocokkan email yang memuat angka itu.
	d := e.newOrder(t, "u4", "paid", "user"+itoa(a)+"7@x.id")
	if ids, _ := listIDs(t, e.h, "/api/admin/orders?q="+itoa(a)+"7"); len(ids) != 1 || ids[0] != float64(d) {
		t.Errorf("q numerik cocok email: %v", ids)
	}
	first := decodeMap(t, do(e.h, "GET", "/api/admin/orders?limit=1", "admin", ""))["items"].([]any)[0].(map[string]any)
	if first["customerEmail"] == nil || first["total"] == nil || first["createdAt"] == nil || first["status"] == nil {
		t.Errorf("bentuk baris: %v", first)
	}
	if rec := do(e.h, "GET", "/api/admin/orders?limit=0", "admin", ""); rec.Code != 400 {
		t.Errorf("limit 0: %d", rec.Code)
	}
}

func TestAdminOrderDetailRefundable(t *testing.T) {
	e := newAdminOrdersEnv(t)
	id := e.newOrder(t, "u9", "delivered", "pembeli@x.id")
	var total int64
	var paymentID int64
	if err := e.pool.QueryRow(context.Background(), `SELECT o.total, p.id FROM orders o JOIN payments p ON p.order_id=o.id WHERE o.id=$1`, id).Scan(&total, &paymentID); err != nil {
		t.Fatal(err)
	}
	get := func() map[string]any {
		rec := do(e.h, "GET", "/api/admin/orders/"+itoa(id), "admin", "")
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		return decodeMap(t, rec)
	}
	if got := get()["refundableAmount"]; got != float64(total) {
		t.Errorf("tanpa refund: %v want %d", got, total)
	}
	for _, r := range []struct {
		amount int64
		status string
	}{{30000, "succeeded"}, {20000, "pending"}, {5000, "failed"}} {
		e.exec(t, `INSERT INTO refunds (order_id, payment_id, amount, reason, status, admin_user_id) VALUES ($1,$2,$3,'alasan uji',$4,'a1')`, id, paymentID, r.amount, r.status)
	}
	e.exec(t, `UPDATE orders SET refunded_amount = 30000 WHERE id=$1`, id)
	v := get()
	if v["refundableAmount"] != float64(total-50000) {
		t.Errorf("refundableAmount: %v want %d", v["refundableAmount"], total-50000)
	}
	if v["customerEmail"] != "pembeli@x.id" || v["customerName"] != "Budi" || v["userId"] != "u9" || v["id"] != float64(id) || v["total"] != float64(total) {
		t.Errorf("data pelanggan: %v", v)
	}
	pay, _ := v["payment"].(map[string]any)
	if pay["provider"] != "dummy" || pay["reference"] == nil || pay["status"] != "paid" {
		t.Errorf("payment admin: %v", v["payment"])
	}
	if len(v["refunds"].([]any)) != 3 || len(v["items"].([]any)) != 1 {
		t.Errorf("refunds/items: %v", v)
	}
	// Admin boleh melihat order milik user mana pun; yang tidak ada → 404.
	for _, path := range []string{"/api/admin/orders/999999", "/api/admin/orders/abc"} {
		if rec := do(e.h, "GET", path, "admin", ""); rec.Code != 404 || errCode(t, rec) != "not_found" {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
	// Refund melebihi total tidak membuat sisa negatif.
	e.exec(t, `UPDATE refunds SET amount = $2 WHERE order_id=$1 AND status='pending'`, id, total)
	if got := get()["refundableAmount"]; got != float64(0) {
		t.Errorf("sisa tidak boleh negatif: %v", got)
	}
}

func TestOrderEventsHideAdminDataFromCustomer(t *testing.T) {
	e := newAdminOrdersEnv(t)
	id := e.newOrder(t, "u1", "shipped", "u@x.id")
	e.exec(t, `INSERT INTO order_events (order_id, event_type, data) VALUES ($1,'shipment_created','{"courier":"DUMMY","adminUserId":"a1","adminNote":"rahasia"}')`, id)
	path := "/api/orders/" + itoa(id)

	data := func(token, path string) map[string]any {
		rec := do(e.h, "GET", path, token, "")
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
		for _, ev := range decodeMap(t, rec)["events"].([]any) {
			if m := ev.(map[string]any); m["type"] == "shipment_created" {
				return m["data"].(map[string]any)
			}
		}
		t.Fatal("event shipment_created tidak ada")
		return nil
	}
	if d := data("user", path); d["courier"] != "DUMMY" || len(d) != 1 {
		t.Errorf("pelanggan hanya boleh melihat data publik: %v", d)
	}
	if d := data("admin", "/api/admin/orders/"+itoa(id)); d["adminUserId"] != "a1" || d["adminNote"] != "rahasia" {
		t.Errorf("admin harus melihat data lengkap: %v", d)
	}
}

func TestSearchParamsRejectNULAndInvalidUTF8(t *testing.T) {
	e := newAdminOrdersEnv(t)
	for _, path := range []string{
		"/api/admin/orders?q=", "/api/admin/inventory/variants?search=",
		"/api/admin/products?search=", "/api/admin/products?category=", "/api/products?search=", "/api/products?category=",
	} {
		for _, bad := range []string{"a%00b", "%FF%FE", "%C3%28"} {
			rec := do(e.h, "GET", path+bad, "admin", "")
			if rec.Code != 400 || errCode(t, rec) != "validation_error" {
				t.Errorf("%s%s: %d %s", path, bad, rec.Code, rec.Body.String())
			}
		}
		if rec := do(e.h, "GET", path+strings.Repeat("a", 101), "admin", ""); rec.Code != 400 {
			t.Errorf("%s 101 karakter: %d", path, rec.Code)
		}
		if rec := do(e.h, "GET", path+strings.Repeat("a", 100), "admin", ""); rec.Code != 200 {
			t.Errorf("%s 100 karakter: %d", path, rec.Code)
		}
		if rec := do(e.h, "GET", path+"kaos%20%C3%A9", "admin", ""); rec.Code != 200 {
			t.Errorf("%s UTF-8 valid: %d %s", path, rec.Code, rec.Body.String())
		}
	}
}
