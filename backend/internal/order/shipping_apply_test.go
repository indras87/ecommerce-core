package order_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/testutil"
)

var shipNow = time.Date(2030, 2, 3, 4, 5, 6, 0, time.UTC)

// shippedOrder membuat order berstatus shipped dengan satu shipment berstatus shipped.
func shippedOrder(t *testing.T, pool *pgxpool.Pool, tracking string) int64 {
	t.Helper()
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	id := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{Status: "shipped", Items: []testutil.ItemOpts{{VariantID: v, Quantity: 1}}})
	if _, err := pool.Exec(ctx, `INSERT INTO shipments (order_id, provider, courier, service, cost, tracking_number, status)
		VALUES ($1, 'dummy', 'DUMMY', 'REG', 10000, $2, 'shipped')`, id, tracking); err != nil {
		t.Fatal(err)
	}
	return id
}

func shipNotif(tracking string, st shipping.Status) shipping.Notification {
	return shipping.Notification{TrackingNumber: tracking, ProviderRef: tracking, Status: st, Raw: []byte(`{}`)}
}

func shipSvc(pool *pgxpool.Pool) *order.Service {
	return order.NewService(pool, func() time.Time { return shipNow }, 0)
}

func TestShippingInTransitThenDelivered(t *testing.T) {
	pool := testutil.NewDB(t)
	id := shippedOrder(t, pool, "TRK1")
	svc := shipSvc(pool)

	if out, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK1", shipping.StatusInTransit)); err != nil || out != order.Applied {
		t.Fatal(out, err)
	}
	if scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "shipped" ||
		scan[string](t, pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != "in_transit" ||
		eventCount(t, pool, id, "shipment_in_transit") != 1 {
		t.Fatal("in_transit: order tetap shipped, shipment in_transit, satu event")
	}
	if out, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK1", shipping.StatusDelivered)); err != nil || out != order.Applied {
		t.Fatal(out, err)
	}
	if scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "delivered" ||
		scan[string](t, pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != "delivered" ||
		!scan[time.Time](t, pool, `SELECT delivered_at FROM orders WHERE id=$1`, id).Equal(shipNow) ||
		eventCount(t, pool, id, "order_delivered") != 1 {
		t.Fatal("delivered: order dan shipment delivered, delivered_at = jam suntikan, satu event")
	}
}

func TestShippingDeliveredSetsTimestampOnce(t *testing.T) {
	pool := testutil.NewDB(t)
	id := shippedOrder(t, pool, "TRK2")
	var calls atomic.Int64
	// jam maju tiap dibaca: kalau delivered_at ditimpa, nilainya berubah
	svc := order.NewService(pool, func() time.Time { return shipNow.Add(time.Duration(calls.Add(1)) * time.Hour) }, 0)

	if out, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK2", shipping.StatusDelivered)); err != nil || out != order.Applied {
		t.Fatal(out, err)
	}
	first := scan[time.Time](t, pool, `SELECT delivered_at FROM orders WHERE id=$1`, id)
	for i := 0; i < 3; i++ {
		if out, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK2", shipping.StatusDelivered)); err != nil || out != order.Ignored {
			t.Fatalf("ulang %d: %v %v", i, out, err)
		}
	}
	if got := scan[time.Time](t, pool, `SELECT delivered_at FROM orders WHERE id=$1`, id); !got.Equal(first) {
		t.Errorf("delivered_at berubah: %v → %v", first, got)
	}
	if eventCount(t, pool, id, "order_delivered") != 1 {
		t.Error("event order_delivered harus satu")
	}
}

func TestShippingRegressIgnored(t *testing.T) {
	pool := testutil.NewDB(t)
	id := shippedOrder(t, pool, "TRK3")
	svc := shipSvc(pool)
	if _, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK3", shipping.StatusDelivered)); err != nil {
		t.Fatal(err)
	}
	for _, st := range []shipping.Status{shipping.StatusInTransit, shipping.StatusShipped, shipping.StatusPending, shipping.StatusFailed} {
		if out, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK3", st)); err != nil || out != order.Ignored {
			t.Errorf("%s setelah delivered: %v %v", st, out, err)
		}
	}
	if scan[string](t, pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != "delivered" ||
		scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "delivered" ||
		eventCount(t, pool, id, "shipment_in_transit") != 0 || eventCount(t, pool, id, "shipment_failed") != 0 {
		t.Error("status mundur tidak boleh mengubah apa pun")
	}
}

func TestShippingFailedKeepsOrderShipped(t *testing.T) {
	pool := testutil.NewDB(t)
	id := shippedOrder(t, pool, "TRK4")
	svc := shipSvc(pool)
	if _, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK4", shipping.StatusInTransit)); err != nil {
		t.Fatal(err)
	}
	if out, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK4", shipping.StatusFailed)); err != nil || out != order.Applied {
		t.Fatal(out, err)
	}
	if scan[string](t, pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != "failed" ||
		scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "shipped" ||
		eventCount(t, pool, id, "shipment_failed") != 1 {
		t.Error("failed: shipment failed, order tetap shipped, satu event")
	}
	// delivered setelah failed: peringkat lebih rendah, diabaikan
	if out, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK4", shipping.StatusDelivered)); err != nil || out != order.Ignored {
		t.Errorf("delivered setelah failed: %v %v", out, err)
	}
}

func TestShippingErrorsAndNonShippedOrder(t *testing.T) {
	pool := testutil.NewDB(t)
	id := shippedOrder(t, pool, "TRK5")
	svc := shipSvc(pool)
	if _, err := svc.ApplyShipping(ctx, "dummy", shipNotif("NOPE", shipping.StatusDelivered)); !errors.Is(err, order.ErrShipmentNotFound) {
		t.Errorf("resi tak dikenal: %v", err)
	}
	if _, err := svc.ApplyShipping(ctx, "lain", shipNotif("TRK5", shipping.StatusDelivered)); !errors.Is(err, order.ErrShipmentNotFound) {
		t.Errorf("provider berbeda: %v", err)
	}
	if _, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK5", "bogus")); !errors.Is(err, order.ErrInvalidShippingNotification) {
		t.Errorf("status tak dikenal: %v", err)
	}
	// order sudah refunded: notifikasi diabaikan tanpa error, shipment tidak berubah
	if _, err := pool.Exec(ctx, `UPDATE orders SET status='refunded' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	if out, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK5", shipping.StatusDelivered)); err != nil || out != order.Ignored {
		t.Fatalf("order refunded: %v %v", out, err)
	}
	if scan[string](t, pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != "shipped" ||
		scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "refunded" {
		t.Error("order refunded dan shipment tidak boleh berubah")
	}
}

// Notifikasi delivered berulang dan bersamaan: tepat satu yang Applied.
// Uji mutasi: hapus "FOR UPDATE" dari GetOrderForUpdate dan GetShipmentForUpdate (orders.sql, make sqlc);
// test ini harus gagal. Sudah dicoba.
func TestShippingConcurrentDeliveredOnce(t *testing.T) {
	pool := testutil.NewDB(t)
	svc := shipSvc(pool)
	const rounds, workers = 15, 10
	for r := 0; r < rounds; r++ {
		id := shippedOrder(t, pool, "CONC"+string(rune('A'+r)))
		track := "CONC" + string(rune('A'+r))
		var applied atomic.Int64
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				st := shipping.StatusDelivered
				if i%5 == 4 {
					st = shipping.StatusInTransit
				}
				out, err := svc.ApplyShipping(ctx, "dummy", shipNotif(track, st))
				if err != nil {
					t.Error(err)
				}
				if out == order.Applied && st == shipping.StatusDelivered {
					applied.Add(1)
				}
			}()
		}
		close(start)
		wg.Wait()
		if applied.Load() != 1 || eventCount(t, pool, id, "order_delivered") != 1 ||
			scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "delivered" ||
			scan[string](t, pool, `SELECT status FROM shipments WHERE order_id=$1`, id) != "delivered" {
			t.Fatalf("putaran %d: delivered applied %d, event %d", r, applied.Load(), eventCount(t, pool, id, "order_delivered"))
		}
	}
}

// Email ajakan ulasan terkirim tepat sekali, saat barang diterima.
func TestDeliveredSendsReviewInviteOnce(t *testing.T) {
	pool := testutil.NewDB(t)
	svc, m := shipSvc(pool), &mail.Fake{}
	svc.Mailer, svc.StoreURL = m, "http://toko.test"
	id := shippedOrder(t, pool, "TRK1")
	for _, st := range []shipping.Status{shipping.StatusInTransit, shipping.StatusDelivered, shipping.StatusDelivered} {
		if _, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK1", st)); err != nil {
			t.Fatal(err)
		}
		if st == shipping.StatusInTransit && len(m.Messages()) != 0 {
			t.Fatal("email terkirim sebelum barang diterima")
		}
	}
	if n := len(m.Messages()); n != 1 || !strings.Contains(m.Messages()[0].HTML, fmt.Sprintf("http://toko.test/orders/%d/review", id)) {
		t.Fatalf("email: %d", n)
	}

	// Semua produknya sudah dihapus: tidak ada yang bisa diulas, jadi tidak ada email.
	shippedOrder(t, pool, "TRK2")
	if _, err := pool.Exec(ctx, `DELETE FROM products`); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApplyShipping(ctx, "dummy", shipNotif("TRK2", shipping.StatusDelivered)); err != nil || len(m.Messages()) != 1 {
		t.Fatalf("%v email=%d", err, len(m.Messages()))
	}
}

func TestReviewerName(t *testing.T) {
	for in, want := range map[string]string{"": "Pembeli", "  ": "Pembeli", "Rani": "Rani", "Rani Putri": "Rani P.", " budi  dwi santoso ": "budi S.", "Édith élan": "Édith É."} {
		if got := order.ReviewerName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
