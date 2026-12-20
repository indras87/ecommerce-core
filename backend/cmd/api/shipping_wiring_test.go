package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/httpapi"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/shipping"
	shipdummy "ecommerce-core/backend/internal/shipping/dummy"
	"ecommerce-core/backend/internal/testutil"
)

// Provider dummy sungguhan: simulate-next mengirim notifikasi bertanda tangan lewat HTTP ke router sendiri.
func TestDummyShippingSimulationEndToEnd(t *testing.T) {
	pool := testutil.NewDB(t)
	prov := shipdummy.New("rahasia-uji", "")
	orders := order.NewService(pool, time.Now, 0)
	var sim shipping.Simulator = prov
	h := httpapi.NewRouter(httpapi.Deps{
		Pool: pool, Verifier: auth.Fake{"admin": {UserID: "a1", Admin: true}}, Orders: orders,
		Shipping: prov, ShippingSimulator: sim, StoreOrigin: shipping.Origin{City: "Bandung", PostalCode: "40132"},
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	prov.PostURL = srv.URL + "/webhooks/shipping/dummy"

	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	id := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{Status: "paid", Items: []testutil.ItemOpts{{VariantID: v, Quantity: 1}}})
	call := func(path string) (int, map[string]any) {
		req, _ := http.NewRequest("POST", srv.URL+"/api/admin/orders/"+itoa(id)+path, strings.NewReader(""))
		req.Header.Set("Authorization", "Bearer admin")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var body map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&body)
		return resp.StatusCode, body
	}

	code, body := call("/shipment")
	if code != 201 || !strings.HasPrefix(body["trackingNumber"].(string), "DMY") || body["status"] != "shipped" {
		t.Fatalf("buat pengiriman: %d %v", code, body)
	}
	for _, want := range []string{"in_transit", "delivered"} {
		if code, body := call("/shipment/simulate-next"); code != 200 || body["status"] != want {
			t.Fatalf("simulate %s: %d %v", want, code, body)
		}
	}
	var status string
	if err := pool.QueryRow(t.Context(), `SELECT status FROM orders WHERE id=$1`, id).Scan(&status); err != nil || status != "delivered" {
		t.Fatalf("order %q %v", status, err)
	}
	if code, body := call("/shipment/simulate-next"); code != 409 {
		t.Errorf("setelah delivered: %d %v", code, body)
	}
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }
