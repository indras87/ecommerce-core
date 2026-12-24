package order_test

import (
	"context"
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

// shipProv mencatat panggilan CreateShipment. before dipanggil sebelum provider "menjawab" (untuk
// menyisipkan aksi admin lain atau menahan semua pemanggil di satu titik).
type shipProv struct {
	shipping.Fake
	calls  atomic.Int64
	last   shipping.ShipmentRequest
	before func()
	mu     sync.Mutex
}

func (p *shipProv) CreateShipment(ctx context.Context, req shipping.ShipmentRequest) (shipping.Shipment, error) {
	p.calls.Add(1)
	p.mu.Lock()
	p.last = req
	p.mu.Unlock()
	if p.before != nil {
		p.before()
	}
	return p.Fake.CreateShipment(ctx, req)
}

var shipOrigin = shipping.Origin{City: "Bandung", PostalCode: "40132"}

func paidOrder(t *testing.T, pool *pgxpool.Pool, status string) (id, variantID int64) {
	t.Helper()
	variantID = testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 10})
	id = testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{Status: status, Items: []testutil.ItemOpts{{VariantID: variantID, Quantity: 2}}})
	return id, variantID
}

func shipmentCount(t *testing.T, pool *pgxpool.Pool, orderID int64) int {
	return scan[int](t, pool, `SELECT count(*) FROM shipments WHERE order_id=$1`, orderID)
}

func TestCreateShipmentMovesOrderToShipped(t *testing.T) {
	pool := testutil.NewDB(t)
	id, _ := paidOrder(t, pool, "paid")
	prov := &shipProv{}
	got, err := newSvc(pool).CreateShipment(ctx, id, prov, shipOrigin, "admin-1")
	if err != nil {
		t.Fatal(err)
	}
	want := order.Shipment{OrderID: id, Courier: "DUMMY", Service: "REG", TrackingNumber: got.TrackingNumber, Status: "shipped"}
	if got != want || got.TrackingNumber == "" {
		t.Fatalf("got %+v", got)
	}
	if scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "shipped" {
		t.Error("order harus shipped")
	}
	if scan[int64](t, pool, `SELECT cost FROM shipments WHERE order_id=$1`, id) != 10000 ||
		scan[string](t, pool, `SELECT provider FROM shipments WHERE order_id=$1`, id) != "fake" ||
		scan[string](t, pool, `SELECT tracking_number FROM shipments WHERE order_id=$1`, id) != got.TrackingNumber {
		t.Error("kolom shipment: cost dari order, provider dan resi dari provider")
	}
	if eventCount(t, pool, id, "shipment_created") != 1 ||
		scan[string](t, pool, `SELECT data->>'adminUserId' FROM order_events WHERE order_id=$1 AND event_type='shipment_created'`, id) != "admin-1" {
		t.Error("event shipment_created dengan admin")
	}
	req := prov.last
	if req.Reference != fmt.Sprintf("ORDER-%d", id) || req.Origin != shipOrigin ||
		req.Courier != "DUMMY" || req.Service != "REG" || req.Destination.City != "Jakarta Pusat" ||
		len(req.Items) != 1 || req.Items[0].Quantity != 2 || req.Items[0].WeightGrams <= 0 {
		t.Errorf("request ke provider: %+v", req)
	}
}

// Email berisi resi terkirim sekali setelah pengiriman tersimpan, dan tidak pernah saat gagal.
func TestCreateShipmentSendsEmail(t *testing.T) {
	pool := testutil.NewDB(t)
	id, _ := paidOrder(t, pool, "paid")
	svc, m := newSvc(pool), &mail.Fake{}
	svc.Mailer, svc.StoreURL = m, "http://toko.test"

	down := &shipProv{Fake: shipping.Fake{Err: errors.New("kurir mati")}}
	if _, err := svc.CreateShipment(ctx, id, down, shipOrigin, "a"); err == nil || len(m.Messages()) != 0 {
		t.Fatalf("kurir gagal: %v, email %d", err, len(m.Messages()))
	}
	sh, err := svc.CreateShipment(ctx, id, &shipProv{}, shipOrigin, "a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateShipment(ctx, id, &shipProv{}, shipOrigin, "a"); !errors.Is(err, order.ErrShipmentExists) {
		t.Fatal(err)
	}
	sent := m.Messages()
	if len(sent) != 1 || sent[0].To != scan[string](t, pool, `SELECT customer_email FROM orders WHERE id=$1`, id) {
		t.Fatalf("email: %+v", sent)
	}
	for _, want := range []string{sh.TrackingNumber, "DUMMY REG", fmt.Sprintf("http://toko.test/orders/%d", id), scan[string](t, pool, `SELECT recipient_name || ', ' || city FROM orders WHERE id=$1`, id)} {
		if !strings.Contains(sent[0].HTML, want) {
			t.Errorf("email tidak memuat %q", want)
		}
	}
	if phone := scan[string](t, pool, `SELECT phone FROM orders WHERE id=$1`, id); strings.Contains(sent[0].HTML, phone) {
		t.Error("nomor telepon tidak boleh ada di email")
	}
}

type brokenMailer struct{}

func (brokenMailer) Send(context.Context, mail.Message) error { return errors.New("smtp mati") }

// Server email mati: pengiriman tetap berhasil.
func TestCreateShipmentSurvivesMailFailure(t *testing.T) {
	pool := testutil.NewDB(t)
	id, _ := paidOrder(t, pool, "paid")
	svc := newSvc(pool)
	svc.Mailer = brokenMailer{}
	if _, err := svc.CreateShipment(ctx, id, &shipProv{}, shipOrigin, "a"); err != nil || shipmentCount(t, pool, id) != 1 {
		t.Fatalf("%v", err)
	}
}

func TestCreateShipmentRejectsWrongState(t *testing.T) {
	for _, st := range []string{"pending_payment", "cancelled", "refunded"} {
		pool := testutil.NewDB(t)
		id, _ := paidOrder(t, pool, st)
		prov := &shipProv{}
		if _, err := newSvc(pool).CreateShipment(ctx, id, prov, shipOrigin, "a"); !errors.Is(err, order.ErrInvalidOrderState) {
			t.Errorf("%s: %v", st, err)
		}
		if prov.calls.Load() != 0 || shipmentCount(t, pool, id) != 0 || scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != st {
			t.Errorf("%s: provider tidak boleh dipanggil dan tidak ada yang berubah", st)
		}
	}
	pool := testutil.NewDB(t)
	if _, err := newSvc(pool).CreateShipment(ctx, 9999, &shipProv{}, shipOrigin, "a"); !errors.Is(err, order.ErrOrderNotFound) {
		t.Errorf("order tidak ada: %v", err)
	}
}

func TestCreateShipmentTwiceReportsExists(t *testing.T) {
	pool := testutil.NewDB(t)
	id, _ := paidOrder(t, pool, "paid")
	svc, prov := newSvc(pool), &shipProv{}
	if _, err := svc.CreateShipment(ctx, id, prov, shipOrigin, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateShipment(ctx, id, prov, shipOrigin, "a"); !errors.Is(err, order.ErrShipmentExists) {
		t.Fatalf("kedua kali: %v", err)
	}
	if prov.calls.Load() != 1 || shipmentCount(t, pool, id) != 1 || eventCount(t, pool, id, "shipment_created") != 1 {
		t.Error("provider dan shipment hanya sekali")
	}
}

func TestCreateShipmentProviderFailureLeavesOrderPaid(t *testing.T) {
	pool := testutil.NewDB(t)
	id, _ := paidOrder(t, pool, "paid")
	svc, prov := newSvc(pool), &shipProv{}
	prov.Err = errors.New("kurir mati")
	if _, err := svc.CreateShipment(ctx, id, prov, shipOrigin, "a"); !errors.Is(err, order.ErrShippingProvider) {
		t.Fatalf("got %v", err)
	}
	if scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "paid" || shipmentCount(t, pool, id) != 0 || eventCount(t, pool, id, "shipment_created") != 0 {
		t.Error("kegagalan provider tidak boleh mengubah order")
	}
	prov.Err = nil // admin mencoba lagi: penjaga tidak boleh tertinggal terkunci
	if _, err := svc.CreateShipment(ctx, id, prov, shipOrigin, "a"); err != nil {
		t.Fatalf("ulang: %v", err)
	}
}

// Admin lain me-refund order saat provider sedang dipanggil: langkah 3 harus melihat status baru.
// Uji mutasi: hapus cek status dari lockPaidWithoutShipment → test ini gagal.
func TestCreateShipmentRechecksStateAfterProvider(t *testing.T) {
	pool := testutil.NewDB(t)
	id, _ := paidOrder(t, pool, "paid")
	prov := &shipProv{before: func() {
		if _, err := pool.Exec(ctx, `UPDATE orders SET status='refunded' WHERE id=$1`, id); err != nil {
			t.Error(err)
		}
	}}
	if _, err := newSvc(pool).CreateShipment(ctx, id, prov, shipOrigin, "a"); !errors.Is(err, order.ErrInvalidOrderState) {
		t.Fatalf("got %v", err)
	}
	if shipmentCount(t, pool, id) != 0 || scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "refunded" {
		t.Error("tidak boleh ada shipment dan status tetap refunded")
	}
}

// Satu proses: penjaga in-flight mencegah panggilan provider ganda.
func TestCreateShipmentOnlyOnce(t *testing.T) {
	pool := testutil.NewDB(t)
	svc := newSvc(pool)
	for round := 0; round < 5; round++ {
		id, _ := paidOrder(t, pool, "paid")
		prov := &shipProv{before: func() { time.Sleep(30 * time.Millisecond) }}
		const workers = 8
		errs := make([]error, workers)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, errs[i] = svc.CreateShipment(ctx, id, prov, shipOrigin, "a")
			}()
		}
		wg.Wait()
		ok := 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, order.ErrShipmentExists) && !errors.Is(err, order.ErrInvalidOrderState):
				t.Fatalf("error tak terduga: %v", err)
			}
		}
		if ok != 1 || prov.calls.Load() != 1 || shipmentCount(t, pool, id) != 1 || eventCount(t, pool, id, "shipment_created") != 1 {
			t.Fatalf("ronde %d: sukses=%d provider=%d shipment=%d", round, ok, prov.calls.Load(), shipmentCount(t, pool, id))
		}
	}
}

// Beberapa "instance" (Service terpisah, tanpa penjaga bersama) menjawab provider bersamaan lalu menyimpan
// bersamaan: hanya lock order di transaksi 2 yang menjaga satu shipment.
// Uji mutasi: ganti GetOrderForUpdate dengan GetOrderByID di lockPaidWithoutShipment → test ini gagal
// (unique violation mentah atau lebih dari satu sukses). Sudah dicoba.
func TestCreateShipmentOnlyOnceAcrossInstances(t *testing.T) {
	pool := testutil.NewDB(t)
	for round := 0; round < 10; round++ {
		id, _ := paidOrder(t, pool, "paid")
		const workers = 4
		var arrived sync.WaitGroup
		arrived.Add(workers)
		gate := make(chan struct{})
		go func() { arrived.Wait(); close(gate) }()
		prov := &shipProv{before: func() {
			arrived.Done()
			select {
			case <-gate:
			case <-time.After(5 * time.Second):
			}
		}}
		errs := make([]error, workers)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, errs[i] = newSvc(pool).CreateShipment(ctx, id, prov, shipOrigin, "a")
			}()
		}
		wg.Wait()
		ok := 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, order.ErrShipmentExists):
				t.Fatalf("ronde %d: error tak terduga: %v", round, err)
			}
		}
		if prov.calls.Load() != workers {
			t.Fatalf("ronde %d: semua instance harus mencapai provider (%d)", round, prov.calls.Load())
		}
		if ok != 1 || shipmentCount(t, pool, id) != 1 || eventCount(t, pool, id, "shipment_created") != 1 ||
			scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) != "shipped" {
			t.Fatalf("ronde %d: sukses=%d shipment=%d", round, ok, shipmentCount(t, pool, id))
		}
	}
}

type answerProv struct {
	shipping.Fake
	res shipping.Shipment
}

func (p *answerProv) CreateShipment(context.Context, shipping.ShipmentRequest) (shipping.Shipment, error) {
	return p.res, nil
}

// Jawaban provider tanpa resi atau dengan status asing tidak boleh membuat order terkirim.
func TestCreateShipmentRejectsUnusableAnswer(t *testing.T) {
	pool := testutil.NewDB(t)
	id, _ := paidOrder(t, pool, "paid")
	for name, res := range map[string]shipping.Shipment{
		"tanpa resi":   {Status: shipping.StatusShipped},
		"status asing": {TrackingNumber: "TRK1", Status: "aneh"},
	} {
		if _, err := newSvc(pool).CreateShipment(ctx, id, &answerProv{res: res}, shipOrigin, "a1"); !errors.Is(err, order.ErrShippingProvider) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if s := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id); s != "paid" || shipmentCount(t, pool, id) != 0 {
		t.Errorf("order %s, pengiriman %d", s, shipmentCount(t, pool, id))
	}
}
