package httpapi

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/refund"
	"ecommerce-core/backend/internal/returns"
	"ecommerce-core/backend/internal/testutil"
)

var returnsNow = time.Date(2030, 6, 3, 12, 0, 0, 0, time.UTC)

const retPhoto = "https://res.cloudinary.com/demo/image/upload/v1/retur1.jpg"

type returnsEnv struct {
	h    http.Handler
	pool *pgxpool.Pool
	mail *mail.Fake
	pay  *payment.Fake
	now  time.Time
}

func newReturnsEnv(t *testing.T) *returnsEnv {
	t.Helper()
	pool := testutil.NewDB(t)
	e := &returnsEnv{pool: pool, mail: &mail.Fake{}, pay: &payment.Fake{}, now: returnsNow}
	clock := func() time.Time { return e.now }
	orders := order.NewService(pool, clock, 0)
	refunds := refund.NewService(pool, e.pay, e.mail)
	verifier := auth.Fake{
		"user":  {UserID: "u1", Email: "u@x.id"},
		"other": {UserID: "u2", Email: "o@x.id"},
		"admin": {UserID: "a1", Admin: true},
	}
	e.h = NewRouter(Deps{Pool: pool, Verifier: verifier, Orders: orders, Refunds: refunds, Payment: e.pay, Mailer: e.mail,
		CloudinaryCloud: "demo", Returns: returns.NewService(pool, clock, e.mail, 7, "demo", refunds)})
	return e
}

func (e *returnsEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// newOrder membuat order delivered milik u1 (delivered_at 2030-06-01): item pertama qty 3, item kedua qty 1, harga 100000.
func (e *returnsEnv) newOrder(t *testing.T) (orderID, item1, item2 int64) {
	t.Helper()
	v1 := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	v2 := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	orderID = testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: "delivered", Items: []testutil.ItemOpts{{VariantID: v1, Quantity: 3}, {VariantID: v2, Quantity: 1}}})
	e.exec(t, `UPDATE orders SET delivered_at=$2 WHERE id=$1`, orderID, time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC))
	e.exec(t, `UPDATE payments SET provider=$2 WHERE order_id=$1`, orderID, e.pay.Name())
	item1 = one[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1 AND variant_id=$2`, orderID, v1)
	item2 = one[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1 AND variant_id=$2`, orderID, v2)
	return
}

func returnBody(item int64, qty int, extra string) string {
	return `{"items":[{"orderItemId":` + itoa(item) + `,"quantity":` + itoa(int64(qty)) + `}],"reason":"damaged","description":"Jahitan lengan robek saat dibuka.","photoUrls":["` + retPhoto + `"]` + extra + `}`
}

func submitPath(orderID int64) string { return "/api/orders/" + itoa(orderID) + "/returns" }

func TestSubmitReturnAuthAndShape(t *testing.T) {
	e := newReturnsEnv(t)
	orderID, item1, _ := e.newOrder(t)
	if rec := do(e.h, "POST", submitPath(orderID), "", returnBody(item1, 1, "")); rec.Code != 401 {
		t.Fatalf("tanpa token: %d", rec.Code)
	}
	rec := do(e.h, "POST", submitPath(orderID), "user", returnBody(item1, 1, ""))
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	m := decodeMap(t, rec)
	if m["orderId"] != float64(orderID) || m["status"] != "requested" || m["id"] == nil || len(m) != 3 {
		t.Fatalf("bentuk respons: %v", m)
	}
	if len(e.mail.Messages()) != 1 {
		t.Error("email ReturnRequested")
	}
}

func TestSubmitReturnErrors(t *testing.T) {
	e := newReturnsEnv(t)
	orderID, item1, _ := e.newOrder(t)
	paid := testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: "paid", Items: []testutil.ItemOpts{{VariantID: testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5}), Quantity: 1}}})
	paidItem := one[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1`, paid)
	cases := []struct {
		name, token, path, body string
		code                    int
		errCode                 string
	}{
		{"milik orang lain", "other", submitPath(orderID), returnBody(item1, 1, ""), 404, "not_found"},
		{"order tidak ada", "user", submitPath(999999), returnBody(item1, 1, ""), 404, "not_found"},
		{"order paid", "user", submitPath(paid), returnBody(paidItem, 1, ""), 409, "order_not_returnable"},
		{"jumlah melebihi", "user", submitPath(orderID), returnBody(item1, 4, ""), 422, "return_quantity_exceeds"},
		{"foto domain lain", "user", submitPath(orderID), strings.Replace(returnBody(item1, 1, ""), retPhoto, "https://evil.example/a.jpg", 1), 422, "invalid_photo_url"},
		{"empat foto", "user", submitPath(orderID), strings.Replace(returnBody(item1, 1, ""), `["`+retPhoto+`"]`, `["`+retPhoto+`","`+retPhoto+`","`+retPhoto+`","`+retPhoto+`"]`, 1), 400, "validation_error"},
		{"deskripsi 9 karakter", "user", submitPath(orderID), strings.Replace(returnBody(item1, 1, ""), "Jahitan lengan robek saat dibuka.", "123456789", 1), 400, "validation_error"},
		{"alasan asing", "user", submitPath(orderID), strings.Replace(returnBody(item1, 1, ""), "damaged", "bosan", 1), 400, "validation_error"},
		{"tanpa item", "user", submitPath(orderID), `{"items":[],"reason":"damaged","description":"Jahitan lengan robek."}`, 400, "validation_error"},
		{"field tak dikenal", "user", submitPath(orderID), returnBody(item1, 1, `,"status":"approved"`), 400, "invalid_json"},
		{"id bukan angka", "user", "/api/orders/abc/returns", returnBody(item1, 1, ""), 404, "not_found"},
	}
	for _, c := range cases {
		rec := do(e.h, "POST", c.path, c.token, c.body)
		if rec.Code != c.code || errCode(t, rec) != c.errCode {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body.String())
		}
	}
	if one[int](t, e.pool, `SELECT count(*) FROM return_requests`) != 0 || len(e.mail.Messages()) != 0 {
		t.Error("permintaan ditolak tidak boleh meninggalkan retur atau email")
	}
}

func TestSubmitReturnWindowAndActive(t *testing.T) {
	e := newReturnsEnv(t)
	orderID, item1, _ := e.newOrder(t)
	e.now = time.Date(2030, 6, 8, 12, 0, 0, 0, time.UTC) // tepat delivered_at + 7 hari
	if rec := do(e.h, "POST", submitPath(orderID), "user", returnBody(item1, 1, "")); rec.Code != 201 {
		t.Fatalf("tepat di batas: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(e.h, "POST", submitPath(orderID), "user", returnBody(item1, 1, "")); rec.Code != 409 || errCode(t, rec) != "return_already_active" {
		t.Fatalf("kedua: %d %s", rec.Code, rec.Body.String())
	}
	other, otherItem, _ := e.newOrder(t)
	e.now = e.now.Add(time.Second)
	if rec := do(e.h, "POST", submitPath(other), "user", returnBody(otherItem, 1, "")); rec.Code != 409 || errCode(t, rec) != "return_window_closed" {
		t.Fatalf("lewat batas: %d %s", rec.Code, rec.Body.String())
	}
}

func TestSubmitReturnConcurrentRequests(t *testing.T) {
	e := newReturnsEnv(t)
	orderID, item1, _ := e.newOrder(t)
	codes := make([]int, 6)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			codes[i] = do(e.h, "POST", submitPath(orderID), "user", returnBody(item1, 1, "")).Code
		}()
	}
	close(start)
	wg.Wait()
	created, conflict := 0, 0
	for _, c := range codes {
		switch c {
		case 201:
			created++
		case 409:
			conflict++
		}
	}
	if created != 1 || conflict != len(codes)-1 {
		t.Fatalf("kode: %v", codes)
	}
}

// submitted membuat retur requested milik u1 lewat API.
func (e *returnsEnv) submitted(t *testing.T) (returnID, orderID, item1 int64) {
	t.Helper()
	orderID, item1, _ = e.newOrder(t)
	rec := do(e.h, "POST", submitPath(orderID), "user", returnBody(item1, 1, ""))
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	return int64(decodeMap(t, rec)["id"].(float64)), orderID, item1
}

func TestReturnCustomerOwnership404(t *testing.T) {
	e := newReturnsEnv(t)
	id, _, _ := e.submitted(t)
	e.exec(t, `UPDATE return_requests SET status='approved' WHERE id=$1`, id)
	rp := "/api/returns/" + itoa(id)
	for _, c := range []struct{ method, path, body string }{
		{"GET", rp, ""}, {"POST", rp + "/cancel", ""}, {"POST", rp + "/ship-back", `{"courier":"JNE","trackingNumber":"JNE123"}`},
	} {
		if rec := do(e.h, c.method, c.path, "other", c.body); rec.Code != 404 || errCode(t, rec) != "not_found" {
			t.Errorf("%s %s: %d %s", c.method, c.path, rec.Code, rec.Body.String())
		}
		if rec := do(e.h, c.method, c.path, "", c.body); rec.Code != 401 {
			t.Errorf("%s %s tanpa token: %d", c.method, c.path, rec.Code)
		}
	}
	rec := do(e.h, "GET", "/api/returns", "other", "")
	if m := decodeMap(t, rec); rec.Code != 200 || m["total"] != float64(0) || len(m["items"].([]any)) != 0 {
		t.Errorf("daftar orang lain: %d %v", rec.Code, m)
	}
	if rec := do(e.h, "GET", "/api/returns", "", ""); rec.Code != 401 {
		t.Errorf("daftar tanpa token: %d", rec.Code)
	}
	if one[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "approved" {
		t.Error("status tidak boleh berubah")
	}
}

func TestReturnListAndDetailShape(t *testing.T) {
	e := newReturnsEnv(t)
	id, orderID, item1 := e.submitted(t)
	rec := do(e.h, "GET", "/api/returns", "user", "")
	m := decodeMap(t, rec)
	if rec.Code != 200 || m["total"] != float64(1) {
		t.Fatalf("%d %v", rec.Code, m)
	}
	it := m["items"].([]any)[0].(map[string]any)
	if it["id"] != float64(id) || it["orderId"] != float64(orderID) || it["status"] != "requested" || it["reason"] != "damaged" || it["createdAt"] == nil {
		t.Errorf("item daftar: %v", it)
	}
	rec = do(e.h, "GET", "/api/returns/"+itoa(id), "user", "")
	d := decodeMap(t, rec)
	if rec.Code != 200 || d["description"] != "Jahitan lengan robek saat dibuka." || d["adminNote"] != nil || d["courier"] != nil || d["trackingNumber"] != nil ||
		len(d["photoUrls"].([]any)) != 1 {
		t.Fatalf("detail: %d %v", rec.Code, d)
	}
	items := d["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["orderItemId"] != float64(item1) || items[0].(map[string]any)["quantity"] != float64(1) {
		t.Errorf("items: %v", items)
	}
	ts := d["timestamps"].(map[string]any)
	if ts["requestedAt"] == nil || ts["approvedAt"] != nil || len(ts) != 7 {
		t.Errorf("timestamps: %v", ts)
	}
}

func TestReturnCancelEndpoint(t *testing.T) {
	e := newReturnsEnv(t)
	id, orderID, item1 := e.submitted(t)
	e.exec(t, `UPDATE return_requests SET status='approved' WHERE id=$1`, id)
	if rec := do(e.h, "POST", "/api/returns/"+itoa(id)+"/cancel", "user", ""); rec.Code != 409 || errCode(t, rec) != "invalid_return_state" {
		t.Fatalf("dari approved: %d %s", rec.Code, rec.Body.String())
	}
	e.exec(t, `UPDATE return_requests SET status='requested' WHERE id=$1`, id)
	codes := make([]int, 4)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = do(e.h, "POST", "/api/returns/"+itoa(id)+"/cancel", "user", "").Code
		}()
	}
	wg.Wait()
	ok, conflict := 0, 0
	for _, c := range codes {
		switch c {
		case 200:
			ok++
		case 409:
			conflict++
		}
	}
	if ok != 1 || conflict != len(codes)-1 {
		t.Fatalf("cancel bersamaan: %v", codes)
	}
	if rec := do(e.h, "GET", "/api/returns/"+itoa(id), "user", ""); decodeMap(t, rec)["status"] != "cancelled" {
		t.Error("status cancelled")
	}
	if rec := do(e.h, "POST", submitPath(orderID), "user", returnBody(item1, 1, "")); rec.Code != 201 {
		t.Errorf("ajukan ulang: %d %s", rec.Code, rec.Body.String())
	}
}

func TestShipBackEndpoint(t *testing.T) {
	e := newReturnsEnv(t)
	id, _, _ := e.submitted(t)
	path := "/api/returns/" + itoa(id) + "/ship-back"
	good := `{"courier":"JNE","trackingNumber":"JNE1234567890"}`
	if rec := do(e.h, "POST", path, "user", good); rec.Code != 409 || errCode(t, rec) != "invalid_return_state" {
		t.Fatalf("dari requested: %d %s", rec.Code, rec.Body.String())
	}
	e.exec(t, `UPDATE return_requests SET status='approved' WHERE id=$1`, id)
	for name, body := range map[string]string{
		"kurir pendek": `{"courier":"J","trackingNumber":"JNE123"}`, "resi pendek": `{"courier":"JNE","trackingNumber":"ab"}`,
		"resi simbol": `{"courier":"JNE","trackingNumber":"JNE 123!"}`, "tanpa body": `{}`,
	} {
		if rec := do(e.h, "POST", path, "user", body); rec.Code != 400 || errCode(t, rec) != "validation_error" {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
	rec := do(e.h, "POST", path, "user", good)
	if m := decodeMap(t, rec); rec.Code != 200 || m["status"] != "shipped_back" || m["id"] != float64(id) {
		t.Fatalf("%d %v", rec.Code, m)
	}
	d := decodeMap(t, do(e.h, "GET", "/api/returns/"+itoa(id), "user", ""))
	if d["courier"] != "JNE" || d["trackingNumber"] != "JNE1234567890" || d["timestamps"].(map[string]any)["shippedBackAt"] == nil {
		t.Errorf("detail setelah ship-back: %v", d)
	}
}
