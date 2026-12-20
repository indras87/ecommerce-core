package httpapi

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/testutil"
)

var shipWebhookNow = time.Date(2030, 3, 4, 5, 6, 7, 0, time.UTC)

type shipWebhookEnv struct {
	h    http.Handler
	pool *pgxpool.Pool
	ship *shipping.Fake
}

func newShipWebhookEnv(t *testing.T) shipWebhookEnv {
	t.Helper()
	pool := testutil.NewDB(t)
	ship := &shipping.Fake{}
	orders := order.NewService(pool, func() time.Time { return shipWebhookNow }, 0)
	return shipWebhookEnv{NewRouter(Deps{Pool: pool, Verifier: testVerifier, Shipping: ship, Orders: orders}), pool, ship}
}

func (e shipWebhookEnv) newShipped(t *testing.T, tracking, orderStatus string) int64 {
	t.Helper()
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
	id := testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: orderStatus, Items: []testutil.ItemOpts{{VariantID: v, Quantity: 1}}})
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO shipments (order_id, provider, courier, service, cost, tracking_number, status)
		VALUES ($1, $2, 'FAKE', 'REG', 10000, $3, 'shipped')`, id, e.ship.Name(), tracking); err != nil {
		t.Fatal(err)
	}
	return id
}

func (e shipWebhookEnv) send(tracking string, st shipping.Status) int {
	e.ship.Enqueue(shipping.Notification{TrackingNumber: tracking, Status: st, Raw: []byte(`{}`)})
	return do(e.h, "POST", "/webhooks/shipping/"+e.ship.Name(), "", `{}`).Code
}

func TestShippingWebhookInvalidSignature401(t *testing.T) {
	e := newShipWebhookEnv(t)
	id := e.newShipped(t, "TRK1", "shipped")
	if rec := do(e.h, "POST", "/webhooks/shipping/"+e.ship.Name(), "", `{}`); rec.Code != 401 { // antrean kosong
		t.Fatalf("got %d", rec.Code)
	}
	if one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id) != "shipped" {
		t.Error("order tidak boleh berubah")
	}
}

func TestShippingWebhookUnknownTracking404(t *testing.T) {
	e := newShipWebhookEnv(t)
	e.newShipped(t, "TRK1", "shipped")
	if code := e.send("TIDAK-ADA", shipping.StatusDelivered); code != 404 {
		t.Fatalf("got %d", code)
	}
}

func TestShippingWebhookDeliveredIdempotent(t *testing.T) {
	e := newShipWebhookEnv(t)
	id := e.newShipped(t, "TRK1", "shipped")
	for _, st := range []shipping.Status{shipping.StatusInTransit, shipping.StatusDelivered, shipping.StatusDelivered, shipping.StatusInTransit} {
		if code := e.send("TRK1", st); code != 200 {
			t.Fatalf("%s: %d", st, code)
		}
	}
	if one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id) != "delivered" ||
		!one[time.Time](t, e.pool, `SELECT delivered_at FROM orders WHERE id=$1`, id).Equal(shipWebhookNow) ||
		one[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='order_delivered'`, id) != 1 {
		t.Error("order delivered, delivered_at sesuai jam, satu event")
	}
}

func TestShippingWebhookRefundedOrderIgnored200(t *testing.T) {
	e := newShipWebhookEnv(t)
	id := e.newShipped(t, "TRK1", "refunded")
	if code := e.send("TRK1", shipping.StatusDelivered); code != 200 {
		t.Fatalf("got %d", code)
	}
	if one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id) != "refunded" ||
		one[string](t, e.pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != "shipped" {
		t.Error("tidak boleh ada perubahan")
	}
}
