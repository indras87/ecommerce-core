package httpapi

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/testutil"
)

// loopbackSim meniru provider dummy tanpa mengimpornya: menghitung status berikutnya lalu mengantre
// notifikasi di Fake dan memanggil webhook router sendiri.
type loopbackSim struct {
	h    *http.Handler
	fake *shipping.Fake
}

func (s loopbackSim) SimulateNext(_ context.Context, tracking string, cur shipping.Status) (shipping.Status, error) {
	var next shipping.Status
	switch cur {
	case shipping.StatusShipped:
		next = shipping.StatusInTransit
	case shipping.StatusInTransit:
		next = shipping.StatusDelivered
	default:
		return "", shipping.ErrNoNextStatus
	}
	s.fake.Enqueue(shipping.Notification{TrackingNumber: tracking, Status: next, Raw: []byte(`{}`)})
	if rec := do(*s.h, "POST", "/webhooks/shipping/"+s.fake.Name(), "", `{}`); rec.Code != 200 {
		return "", errors.New("webhook membalas bukan 200")
	}
	return next, nil
}

type shipmentEnv struct {
	h    http.Handler
	pool *pgxpool.Pool
	prov *shipping.Fake
}

func newShipmentEnv(t *testing.T, withSim bool) *shipmentEnv {
	t.Helper()
	pool := testutil.NewDB(t)
	prov := &shipping.Fake{}
	orders := order.NewService(pool, func() time.Time { return time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC) }, 0)
	e := &shipmentEnv{pool: pool, prov: prov}
	deps := Deps{Pool: pool, Verifier: testVerifier, Shipping: prov, StoreOrigin: shipping.Origin{City: "Bandung", PostalCode: "40132"}, Orders: orders}
	if withSim {
		deps.ShippingSimulator = loopbackSim{&e.h, prov}
	}
	e.h = NewRouter(deps)
	return e
}

func (e *shipmentEnv) newOrder(t *testing.T, status string) int64 {
	t.Helper()
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	return testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: status, Items: []testutil.ItemOpts{{VariantID: v, Quantity: 1}}})
}

func shipPath(id int64) string { return "/api/admin/orders/" + itoa(id) + "/shipment" }

func TestCreateShipmentAdminOnly(t *testing.T) {
	e := newShipmentEnv(t, true)
	id := e.newOrder(t, "paid")
	for _, path := range []string{shipPath(id), shipPath(id) + "/simulate-next"} {
		if rec := do(e.h, "POST", path, "", ""); rec.Code != 401 {
			t.Errorf("%s tanpa login: %d", path, rec.Code)
		}
		if rec := do(e.h, "POST", path, "user", ""); rec.Code != 403 {
			t.Errorf("%s non-admin: %d", path, rec.Code)
		}
	}
	if one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id) != "paid" {
		t.Error("request ditolak tidak boleh mengubah order")
	}
}

func TestCreateShipmentSuccess(t *testing.T) {
	e := newShipmentEnv(t, false)
	id := e.newOrder(t, "paid")
	rec := do(e.h, "POST", shipPath(id), "admin", "")
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	got := decodeMap(t, rec)
	if got["orderId"] != float64(id) || got["courier"] != "DUMMY" || got["service"] != "REG" || got["status"] != "shipped" ||
		got["trackingNumber"] != "FAKE-ORDER-"+itoa(id) || len(got) != 5 {
		t.Errorf("body: %v", got)
	}
	if one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id) != "shipped" ||
		one[int](t, e.pool, `SELECT count(*) FROM shipments WHERE order_id=$1`, id) != 1 ||
		one[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='shipment_created'`, id) != 1 ||
		one[string](t, e.pool, `SELECT data->>'adminUserId' FROM order_events WHERE order_id=$1 AND event_type='shipment_created'`, id) != "a1" {
		t.Error("order shipped, satu shipment, satu event dengan id admin")
	}
	// detail admin ikut menampilkan pengiriman
	detail := decodeMap(t, do(e.h, "GET", "/api/admin/orders/"+itoa(id), "admin", ""))
	if sh, _ := detail["shipment"].(map[string]any); sh["trackingNumber"] != got["trackingNumber"] {
		t.Errorf("detail: %v", detail["shipment"])
	}
}

func TestCreateShipmentErrors(t *testing.T) {
	e := newShipmentEnv(t, false)
	pending := e.newOrder(t, "pending_payment")
	if rec := do(e.h, "POST", shipPath(pending), "admin", ""); rec.Code != 409 || errCode(t, rec) != "invalid_order_state" {
		t.Errorf("pending_payment: %d %s", rec.Code, rec.Body.String())
	}
	for _, path := range []string{shipPath(999999), "/api/admin/orders/abc/shipment"} {
		if rec := do(e.h, "POST", path, "admin", ""); rec.Code != 404 || errCode(t, rec) != "not_found" {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
	paid := e.newOrder(t, "paid")
	if rec := do(e.h, "POST", shipPath(paid), "admin", ""); rec.Code != 201 {
		t.Fatal(rec.Code)
	}
	if rec := do(e.h, "POST", shipPath(paid), "admin", ""); rec.Code != 409 || errCode(t, rec) != "shipment_exists" {
		t.Errorf("kedua kali: %d %s", rec.Code, rec.Body.String())
	}

	failing := e.newOrder(t, "paid")
	e.prov.Err = errors.New("kurir mati")
	rec := do(e.h, "POST", shipPath(failing), "admin", "")
	e.prov.Err = nil
	if rec.Code != 502 || errCode(t, rec) != "shipping_provider_error" {
		t.Errorf("provider gagal: %d %s", rec.Code, rec.Body.String())
	}
	if one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, failing) != "paid" ||
		one[int](t, e.pool, `SELECT count(*) FROM shipments WHERE order_id=$1`, failing) != 0 {
		t.Error("provider gagal: order tetap paid tanpa shipment")
	}
	if rec := do(e.h, "POST", shipPath(failing), "admin", ""); rec.Code != 201 {
		t.Errorf("coba lagi setelah gagal: %d", rec.Code)
	}
}

func TestCreateShipmentConcurrentRequests(t *testing.T) {
	e := newShipmentEnv(t, false)
	for round := 0; round < 5; round++ {
		id := e.newOrder(t, "paid")
		const workers = 6
		codes := make([]int, workers)
		var wg sync.WaitGroup
		for i := range codes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				codes[i] = do(e.h, "POST", shipPath(id), "admin", "").Code
			}()
		}
		wg.Wait()
		created := 0
		for _, c := range codes {
			switch c {
			case 201:
				created++
			case 409:
			default:
				t.Fatalf("kode tak terduga: %v", codes)
			}
		}
		if created != 1 || one[int](t, e.pool, `SELECT count(*) FROM shipments WHERE order_id=$1`, id) != 1 {
			t.Fatalf("ronde %d: harus tepat satu 201: %v", round, codes)
		}
	}
}

func TestSimulateRouteAbsentWhenNotDummy(t *testing.T) {
	e := newShipmentEnv(t, false)
	id := e.newOrder(t, "paid")
	if rec := do(e.h, "POST", shipPath(id), "admin", ""); rec.Code != 201 {
		t.Fatal(rec.Code)
	}
	rec := do(e.h, "POST", shipPath(id)+"/simulate-next", "admin", "")
	if rec.Code != 404 {
		t.Fatalf("rute simulasi tidak boleh ada: %d %s", rec.Code, rec.Body.String())
	}
	if one[string](t, e.pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != "shipped" {
		t.Error("shipment tidak boleh berubah")
	}
}

func TestSimulateNextSequence(t *testing.T) {
	e := newShipmentEnv(t, true)
	id := e.newOrder(t, "paid")
	if rec := do(e.h, "POST", shipPath(id)+"/simulate-next", "admin", ""); rec.Code != 404 {
		t.Errorf("tanpa shipment: %d", rec.Code)
	}
	if rec := do(e.h, "POST", shipPath(999999)+"/simulate-next", "admin", ""); rec.Code != 404 {
		t.Errorf("order tidak ada: %d", rec.Code)
	}
	if rec := do(e.h, "POST", shipPath(id), "admin", ""); rec.Code != 201 {
		t.Fatal(rec.Code)
	}
	for _, want := range []struct{ status, shipment, order string }{
		{"in_transit", "in_transit", "shipped"},
		{"delivered", "delivered", "delivered"},
	} {
		rec := do(e.h, "POST", shipPath(id)+"/simulate-next", "admin", "")
		if rec.Code != 200 || decodeMap(t, rec)["status"] != want.status {
			t.Fatalf("%s: %d %s", want.status, rec.Code, rec.Body.String())
		}
		if one[string](t, e.pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != want.shipment ||
			one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id) != want.order {
			t.Fatalf("setelah %s: shipment/order tidak sesuai", want.status)
		}
	}
	if one[bool](t, e.pool, `SELECT delivered_at IS NOT NULL FROM orders WHERE id=$1`, id) != true {
		t.Error("delivered_at harus terisi")
	}
	if rec := do(e.h, "POST", shipPath(id)+"/simulate-next", "admin", ""); rec.Code != 409 || errCode(t, rec) != "no_next_status" {
		t.Errorf("setelah delivered: %d %s", rec.Code, rec.Body.String())
	}
}

func TestSimulateNextRejectsOrderNotShipped(t *testing.T) {
	e := newShipmentEnv(t, true)
	id := e.newOrder(t, "paid")
	if rec := do(e.h, "POST", shipPath(id), "admin", ""); rec.Code != 201 {
		t.Fatal(rec.Code)
	}
	if _, err := e.pool.Exec(context.Background(), `UPDATE orders SET status='refunded' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	rec := do(e.h, "POST", shipPath(id)+"/simulate-next", "admin", "")
	if rec.Code != 409 || errCode(t, rec) != "invalid_order_state" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if one[string](t, e.pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != "shipped" {
		t.Error("shipment tidak boleh berubah")
	}
}
