package returns_test

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"ecommerce-core/backend/internal/returns"
)

// shippedBack membuat retur dua item (A qty 2, B qty 1) berstatus shipped_back; mengembalikan id item retur A dan B.
func (e *env) shippedBack(t *testing.T) (returnID, orderID, itemA, itemB, varA, varB, riA, riB int64) {
	t.Helper()
	orderID, itemA, itemB, varA, varB = e.newOrder(t, "u1")
	in := submitIn(itemA, 2)
	in.Items = append(in.Items, returns.SubmitItem{OrderItemID: itemB, Quantity: 1})
	var err error
	if returnID, err = e.svc.Submit(ctx, "u1", orderID, in); err != nil {
		t.Fatal(err)
	}
	e.setStatus(t, returnID, "shipped_back")
	riA = scan[int64](t, e.pool, `SELECT id FROM return_request_items WHERE return_request_id=$1 AND order_item_id=$2`, returnID, itemA)
	riB = scan[int64](t, e.pool, `SELECT id FROM return_request_items WHERE return_request_id=$1 AND order_item_id=$2`, returnID, itemB)
	return
}

func (e *env) stock(t *testing.T, variantID int64) int32 {
	return scan[int32](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, variantID)
}

func TestReceiveRestocksOnce(t *testing.T) {
	e := newEnv(t)
	id, orderID, itemA, itemB, varA, varB, riA, riB := e.shippedBack(t) // stok awal: A 7, B 9
	if err := e.svc.Receive(ctx, id, []returns.Decision{{riA, true}, {riB, false}}, "a1"); err != nil {
		t.Fatal(err)
	}
	if e.stock(t, varA) != 9 || e.stock(t, varB) != 9 {
		t.Fatalf("stok A=%d B=%d, want 9 dan 9", e.stock(t, varA), e.stock(t, varB))
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "received" ||
		!scan[bool](t, e.pool, `SELECT received_at IS NOT NULL FROM return_requests WHERE id=$1`, id) {
		t.Error("status received")
	}
	if !scan[bool](t, e.pool, `SELECT restock FROM return_request_items WHERE id=$1`, riA) || scan[bool](t, e.pool, `SELECT restock FROM return_request_items WHERE id=$1`, riB) {
		t.Error("flag restock per item")
	}
	if scan[int](t, e.pool, `SELECT restocked_qty FROM order_items WHERE id=$1`, itemA) != 2 || scan[int](t, e.pool, `SELECT restocked_qty FROM order_items WHERE id=$1`, itemB) != 0 {
		t.Error("restocked_qty")
	}
	if scan[int](t, e.pool, `SELECT count(*) FROM inventory_movements WHERE return_request_id=$1 AND reason='return_restock' AND variant_id=$2 AND delta=2 AND order_id=$3`, id, varA, orderID) != 1 ||
		scan[int](t, e.pool, `SELECT count(*) FROM inventory_movements WHERE return_request_id=$1`, id) != 1 {
		t.Error("movement return_restock memuat returnRequestId, hanya untuk item yang di-restock")
	}
	if scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='return_received'`, orderID) != 1 ||
		scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='stock_restocked'`, orderID) != 1 {
		t.Error("event")
	}
	if m := e.mail.Messages(); !strings.Contains(m[len(m)-1].Subject, "diterima") {
		t.Errorf("email: %+v", m[len(m)-1])
	}
	if err := e.svc.Receive(ctx, id, []returns.Decision{{riA, true}, {riB, true}}, "a1"); !errors.Is(err, returns.ErrInvalidState) {
		t.Fatalf("kedua kali: %v", err)
	}
	if e.stock(t, varA) != 9 || e.stock(t, varB) != 9 {
		t.Fatal("stok tidak boleh naik lagi")
	}
}

func TestReceiveNoRestockLeavesStock(t *testing.T) {
	e := newEnv(t)
	id, orderID, _, _, varA, varB, riA, riB := e.shippedBack(t)
	if err := e.svc.Receive(ctx, id, []returns.Decision{{riA, false}, {riB, false}}, "a1"); err != nil {
		t.Fatal(err)
	}
	if e.stock(t, varA) != 7 || e.stock(t, varB) != 9 || scan[int](t, e.pool, `SELECT count(*) FROM inventory_movements WHERE return_request_id=$1`, id) != 0 {
		t.Fatal("tanpa restock stok tidak berubah")
	}
	if scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='stock_restocked'`, orderID) != 0 {
		t.Error("tanpa restock tidak ada event stock_restocked")
	}
}

func TestReceiveConcurrent(t *testing.T) {
	e := newEnv(t)
	id, _, _, _, varA, varB, riA, riB := e.shippedBack(t)
	const workers = 6
	errs := make([]error, workers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = e.svc.Receive(ctx, id, []returns.Decision{{riA, true}, {riB, true}}, "a1")
		}()
	}
	close(start)
	wg.Wait()
	ok := 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, returns.ErrInvalidState):
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if ok != 1 || e.stock(t, varA) != 9 || e.stock(t, varB) != 10 {
		t.Fatalf("ok=%d stok A=%d B=%d (harus 1, 9, 10)", ok, e.stock(t, varA), e.stock(t, varB))
	}
	if len(e.mail.Messages()) != 2 { // pengajuan + diterima
		t.Errorf("email: %d", len(e.mail.Messages()))
	}
}

func TestReceiveOnlyFromShippedBack(t *testing.T) {
	e := newEnv(t)
	id, _, _, _, varA, _, riA, riB := e.shippedBack(t)
	for _, st := range []string{"requested", "approved", "received", "refunded", "rejected", "cancelled"} {
		e.setStatus(t, id, st)
		if err := e.svc.Receive(ctx, id, []returns.Decision{{riA, true}, {riB, true}}, "a1"); !errors.Is(err, returns.ErrInvalidState) {
			t.Errorf("dari %s: %v", st, err)
		}
	}
	if e.stock(t, varA) != 7 {
		t.Error("stok tidak boleh berubah")
	}
	if err := e.svc.Receive(ctx, 999999, nil, "a1"); !errors.Is(err, returns.ErrNotFound) {
		t.Errorf("tidak ada: %v", err)
	}
}

func TestReceiveDecisionsComplete(t *testing.T) {
	e := newEnv(t)
	id, _, _, _, varA, _, riA, riB := e.shippedBack(t)
	for name, d := range map[string][]returns.Decision{
		"kosong":       nil,
		"kurang satu":  {{riA, true}},
		"ganda":        {{riA, true}, {riA, false}},
		"id asing":     {{riA, true}, {999999, true}},
		"lebih banyak": {{riA, true}, {riB, true}, {999999, false}},
	} {
		if err := e.svc.Receive(ctx, id, d, "a1"); !errors.Is(err, returns.ErrDecisionsIncomplete) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "shipped_back" || e.stock(t, varA) != 7 {
		t.Fatal("keputusan tidak lengkap tidak boleh mengubah apa pun")
	}
}

// restocked_qty dibagi dua sumber (refund dan retur); restock retur tidak boleh melewati sisa dan harus rollback penuh.
func TestReceiveRestockExceedsAfterRefundRestock(t *testing.T) {
	e := newEnv(t)
	id, _, itemA, _, varA, varB, riA, riB := e.shippedBack(t)                                                // A dibeli 3, retur 2
	if _, err := e.pool.Exec(ctx, `UPDATE order_items SET restocked_qty=2 WHERE id=$1`, itemA); err != nil { // refund sebelumnya me-restock 2
		t.Fatal(err)
	}
	err := e.svc.Receive(ctx, id, []returns.Decision{{riA, true}, {riB, true}}, "a1")
	if !errors.Is(err, returns.ErrRestockExceeds) {
		t.Fatalf("got %v", err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "shipped_back" || e.stock(t, varA) != 7 || e.stock(t, varB) != 9 ||
		scan[bool](t, e.pool, `SELECT restock FROM return_request_items WHERE id=$1`, riB) {
		t.Fatal("harus rollback penuh")
	}
	// tanpa restock item A tetap bisa diterima
	if err := e.svc.Receive(ctx, id, []returns.Decision{{riA, false}, {riB, true}}, "a1"); err != nil {
		t.Fatal(err)
	}
	if scan[int](t, e.pool, `SELECT restocked_qty FROM order_items WHERE id=$1`, itemA) != 2 {
		t.Error("restocked_qty A tidak berubah")
	}
}

func TestReceiveRestockPendingRefundCounts(t *testing.T) {
	e := newEnv(t)
	id, orderID, itemA, _, _, _, riA, riB := e.shippedBack(t)
	// refund pending dengan restock 2 unit item A: sisa untuk retur hanya 1 (dibeli 3)
	if _, err := e.pool.Exec(ctx, `WITH r AS (INSERT INTO refunds (order_id, payment_id, amount, reason, status, admin_user_id)
		SELECT $1, id, 1000, 'Refund tertunda', 'pending', 'a1' FROM payments WHERE order_id=$1 RETURNING id)
		INSERT INTO refund_items (refund_id, order_item_id, quantity) SELECT id, $2, 2 FROM r`, orderID, itemA); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Receive(ctx, id, []returns.Decision{{riA, true}, {riB, false}}, "a1"); !errors.Is(err, returns.ErrRestockExceeds) {
		t.Fatalf("got %v", err)
	}
}
