package refund_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/refund"
	"ecommerce-core/backend/internal/testutil"
)

var ctx = context.Background()

func scan[T any](t *testing.T, pool *pgxpool.Pool, sql string, args ...any) (v T) {
	t.Helper()
	if err := pool.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return v
}

type env struct {
	pool *pgxpool.Pool
	prov *payment.Fake
	mail *mail.Fake
	svc  *refund.Service
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := testutil.NewDB(t)
	e := &env{pool: pool, prov: &payment.Fake{}, mail: &mail.Fake{}}
	e.svc = refund.NewService(pool, e.prov, e.mail)
	return e
}

// newOrder membuat order dengan satu varian harga 100000 × qty; total = 100000*qty + 10000 (ongkir).
func (e *env) newOrder(t *testing.T, status string, qty int32) (orderID, itemID, variantID int64) {
	t.Helper()
	variantID = testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	orderID = testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: status, Items: []testutil.ItemOpts{{VariantID: variantID, Quantity: qty}}})
	itemID = scan[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1`, orderID)
	return
}

func (e *env) stock(t *testing.T, variantID int64) int32 {
	return scan[int32](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, variantID)
}

func (e *env) orderState(t *testing.T, id int64) (status, payStatus string, refunded int64) {
	t.Helper()
	status = scan[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id)
	payStatus = scan[string](t, e.pool, `SELECT status FROM payments WHERE order_id=$1`, id)
	refunded = scan[int64](t, e.pool, `SELECT refunded_amount FROM orders WHERE id=$1`, id)
	return
}

func in(orderID, amount int64, restock ...refund.RestockItem) refund.CreateInput {
	return refund.CreateInput{OrderID: orderID, Amount: amount, Reason: "Barang cacat", Restock: restock, AdminUserID: "a1"}
}

func pending(*testing.T) func(context.Context, payment.RefundRequest) (payment.RefundResult, error) {
	return func(_ context.Context, r payment.RefundRequest) (payment.RefundResult, error) {
		return payment.RefundResult{Reference: "PRV-" + r.RefundKey, Status: payment.RefundPending}, nil
	}
}

func TestPartialThenFullRefund(t *testing.T) {
	e := newEnv(t)
	id, _, _ := e.newOrder(t, "delivered", 2) // total 210000
	r, err := e.svc.Create(ctx, in(id, 84000))
	if err != nil || r.Status != "succeeded" || r.Amount != 84000 || r.OrderID != id {
		t.Fatalf("refund 40%%: %+v %v", r, err)
	}
	if st, pay, ref := e.orderState(t, id); st != "delivered" || pay != "partially_refunded" || ref != 84000 {
		t.Fatalf("setelah sebagian: %s %s %d", st, pay, ref)
	}
	if _, err := e.svc.Create(ctx, in(id, 126000)); err != nil {
		t.Fatal(err)
	}
	if st, pay, ref := e.orderState(t, id); st != "refunded" || pay != "refunded" || ref != 210000 {
		t.Fatalf("setelah penuh: %s %s %d", st, pay, ref)
	}
	if _, err := e.svc.Create(ctx, in(id, 1)); !errors.Is(err, refund.ErrInvalidOrderState) {
		t.Fatalf("order refunded: %v", err)
	}
	calls := e.prov.RefundCalls()
	if len(calls) != 2 || calls[0].RefundKey == calls[1].RefundKey || calls[0].Amount != 84000 || calls[0].Reference == "" {
		t.Fatalf("panggilan provider: %+v", calls)
	}
	if n := scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type IN ('refund_created','refund_succeeded')`, id); n != 4 {
		t.Errorf("event refund: %d", n)
	}
	if len(e.mail.Messages()) != 2 {
		t.Errorf("email: %d", len(e.mail.Messages()))
	}
}

func TestRefundValidationAndStates(t *testing.T) {
	e := newEnv(t)
	id, itemID, _ := e.newOrder(t, "paid", 1)
	for name, c := range map[string]refund.CreateInput{
		"amount nol":      in(id, 0),
		"amount negatif":  in(id, -5),
		"alasan pendek":   {OrderID: id, Amount: 1000, Reason: "ab", AdminUserID: "a1"},
		"alasan NUL":      {OrderID: id, Amount: 1000, Reason: "alasan\x00x", AdminUserID: "a1"},
		"alasan panjang":  {OrderID: id, Amount: 1000, Reason: strings.Repeat("a", 501), AdminUserID: "a1"},
		"tanpa admin":     {OrderID: id, Amount: 1000, Reason: "alasan", AdminUserID: " "},
		"restock nol":     in(id, 1000, refund.RestockItem{OrderItemID: itemID, Quantity: 0}),
		"restock bukan 1": in(id, 1000, refund.RestockItem{OrderItemID: 999999, Quantity: 1}),
	} {
		var ie *order.InputError
		if _, err := e.svc.Create(ctx, c); !errors.As(err, &ie) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := e.svc.Create(ctx, in(999999, 1000)); !errors.Is(err, refund.ErrOrderNotFound) {
		t.Errorf("order tidak ada: %v", err)
	}
	for _, st := range []string{"pending_payment", "cancelled"} {
		oid, _, _ := e.newOrder(t, st, 1)
		if _, err := e.svc.Create(ctx, in(oid, 1000)); !errors.Is(err, refund.ErrInvalidOrderState) {
			t.Errorf("%s: %v", st, err)
		}
	}
	if len(e.prov.RefundCalls()) != 0 || scan[int](t, e.pool, `SELECT count(*) FROM refunds`) != 0 {
		t.Error("input ditolak tidak boleh membuat refund atau memanggil provider")
	}
	if _, err := e.svc.Create(ctx, in(id, 110001)); !errors.Is(err, refund.ErrExceedsRemaining) {
		t.Errorf("melebihi total: %v", err)
	}
}

func TestRefundConcurrentExceedsRemaining(t *testing.T) {
	e := newEnv(t)
	id, _, _ := e.newOrder(t, "paid", 2) // total 210000: tepat tiga refund 70000 muat
	const workers = 8
	var wg sync.WaitGroup
	errs := make([]error, workers)
	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = e.svc.Create(ctx, in(id, 70000))
		}()
	}
	close(start)
	wg.Wait()
	ok := 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, refund.ErrExceedsRemaining), errors.Is(err, refund.ErrInvalidOrderState): // order sudah refunded
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if ok != 3 {
		t.Fatalf("sukses %d, want 3", ok)
	}
	if st, pay, ref := e.orderState(t, id); st != "refunded" || pay != "refunded" || ref != 210000 {
		t.Fatalf("%s %s %d", st, pay, ref)
	}
}

// Refund 40% dan 70% bersamaan: hanya satu yang boleh lolos, apa pun urutannya, dengan hasil provider pending
// (jumlah pending harus ikut mengurangi sisa).
func TestRefundConcurrentPendingCountsAgainstRemaining(t *testing.T) {
	e := newEnv(t)
	e.prov.RefundFn = pending(t)
	id, _, _ := e.newOrder(t, "paid", 1) // total 110000
	amounts := []int64{44000, 77000}
	var wg sync.WaitGroup
	errs := make([]error, len(amounts))
	start := make(chan struct{})
	for i, a := range amounts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = e.svc.Create(ctx, in(id, a))
		}()
	}
	close(start)
	wg.Wait()
	ok, exceeded := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, refund.ErrExceedsRemaining):
			exceeded++
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if ok != 1 || exceeded != 1 {
		t.Fatalf("ok=%d exceeded=%d", ok, exceeded)
	}
}

func TestRestockExceeds(t *testing.T) {
	e := newEnv(t)
	id, item, v := e.newOrder(t, "paid", 2)
	if _, err := e.svc.Create(ctx, in(id, 1000, refund.RestockItem{OrderItemID: item, Quantity: 3})); !errors.Is(err, refund.ErrRestockExceeds) {
		t.Fatalf("lebih dari dibeli: %v", err)
	}
	if _, err := e.svc.Create(ctx, in(id, 1000, refund.RestockItem{OrderItemID: item, Quantity: 2})); err != nil {
		t.Fatal(err)
	}
	if got := e.stock(t, v); got != 10 {
		t.Fatalf("stok %d, want 10 (8 + 2)", got)
	}
	// semua unit sudah kembali: restock lagi ditolak, restocked_qty tidak melewati quantity
	if _, err := e.svc.Create(ctx, in(id, 1000, refund.RestockItem{OrderItemID: item, Quantity: 1})); !errors.Is(err, refund.ErrRestockExceeds) {
		t.Fatalf("restock ulang: %v", err)
	}
	if got := scan[int](t, e.pool, `SELECT restocked_qty FROM order_items WHERE id=$1`, item); got != 2 {
		t.Fatalf("restocked_qty %d", got)
	}
	if got := scan[int](t, e.pool, `SELECT count(*) FROM refunds`); got != 1 {
		t.Fatalf("refund yang ditolak tidak boleh tersimpan: %d", got)
	}
}

func TestRestockPendingCountsAgainstAvailable(t *testing.T) {
	e := newEnv(t)
	e.prov.RefundFn = pending(t)
	id, item, _ := e.newOrder(t, "paid", 2)
	if _, err := e.svc.Create(ctx, in(id, 1000, refund.RestockItem{OrderItemID: item, Quantity: 2})); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Create(ctx, in(id, 1000, refund.RestockItem{OrderItemID: item, Quantity: 1})); !errors.Is(err, refund.ErrRestockExceeds) {
		t.Fatalf("restock pending harus dihitung: %v", err)
	}
}

func TestRestockOnlyOnSucceeded(t *testing.T) {
	e := newEnv(t)
	e.prov.RefundFn = pending(t)
	id, item, v := e.newOrder(t, "paid", 2)
	r, err := e.svc.Create(ctx, in(id, 50000, refund.RestockItem{OrderItemID: item, Quantity: 1}))
	if err != nil || r.Status != "pending" {
		t.Fatalf("%+v %v", r, err)
	}
	if e.stock(t, v) != 8 || scan[int](t, e.pool, `SELECT restocked_qty FROM order_items WHERE id=$1`, item) != 0 {
		t.Fatal("pending tidak boleh mengubah stok")
	}
	if _, _, ref := e.orderState(t, id); ref != 0 {
		t.Fatalf("refunded_amount %d", ref)
	}
	if ref := scan[string](t, e.pool, `SELECT provider_reference FROM refunds WHERE id=$1`, r.ID); ref == "" {
		t.Fatal("provider_reference harus tersimpan untuk notifikasi async")
	}
	if got, err := e.svc.FindByProviderRef(ctx, "dummy", fmt.Sprintf("PRV-refund-%d", r.ID)); err != nil || got != r.ID {
		t.Fatalf("FindByProviderRef: %d %v", got, err)
	}
	if _, err := e.svc.FindByProviderRef(ctx, "dummy", "tidak-ada"); !errors.Is(err, refund.ErrRefundNotFound) {
		t.Fatalf("referensi tidak ada: %v", err)
	}
	if err := e.svc.Finalize(ctx, r.ID, "succeeded"); err != nil {
		t.Fatal(err)
	}
	if e.stock(t, v) != 9 || scan[int](t, e.pool, `SELECT restocked_qty FROM order_items WHERE id=$1`, item) != 1 {
		t.Fatalf("stok %d", e.stock(t, v))
	}
	if st, pay, ref := e.orderState(t, id); st != "paid" || pay != "partially_refunded" || ref != 50000 {
		t.Fatalf("%s %s %d", st, pay, ref)
	}
	if err := e.svc.Finalize(ctx, r.ID, "succeeded"); err != nil {
		t.Fatal(err)
	}
	if e.stock(t, v) != 9 {
		t.Fatalf("Finalize kedua menaikkan stok lagi: %d", e.stock(t, v))
	}
}

func TestFinalizeIdempotent(t *testing.T) {
	e := newEnv(t)
	e.prov.RefundFn = pending(t)
	id, _, _ := e.newOrder(t, "paid", 1)
	r, _ := e.svc.Create(ctx, in(id, 110000))
	for range 3 {
		if err := e.svc.Finalize(ctx, r.ID, "succeeded"); err != nil {
			t.Fatal(err)
		}
	}
	// final tidak bisa dibalik oleh notifikasi yang datang terlambat atau berulang
	if err := e.svc.Finalize(ctx, r.ID, "failed"); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Finalize(ctx, r.ID, "pending"); err != nil {
		t.Fatal(err)
	}
	if st, pay, ref := e.orderState(t, id); st != "refunded" || pay != "refunded" || ref != 110000 {
		t.Fatalf("%s %s %d", st, pay, ref)
	}
	if scan[string](t, e.pool, `SELECT status FROM refunds WHERE id=$1`, r.ID) != "succeeded" {
		t.Fatal("refund harus tetap succeeded")
	}
	if n := len(e.mail.Messages()); n != 1 {
		t.Fatalf("email %d, want 1", n)
	}
	if err := e.svc.Finalize(ctx, 999999, "succeeded"); !errors.Is(err, refund.ErrRefundNotFound) {
		t.Fatalf("refund tidak ada: %v", err)
	}
	if err := e.svc.Finalize(ctx, r.ID, "bogus"); err == nil {
		t.Fatal("status tak dikenal harus ditolak")
	}
}

func TestFinalizeConcurrentAppliesOnce(t *testing.T) {
	e := newEnv(t)
	e.prov.RefundFn = pending(t)
	id, item, v := e.newOrder(t, "paid", 1)
	r, _ := e.svc.Create(ctx, in(id, 110000, refund.RestockItem{OrderItemID: item, Quantity: 1}))
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := e.svc.Finalize(ctx, r.ID, "succeeded"); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if e.stock(t, v) != 10 {
		t.Fatalf("stok %d, want 10 (dikembalikan sekali)", e.stock(t, v))
	}
	if _, _, ref := e.orderState(t, id); ref != 110000 {
		t.Fatalf("refunded_amount %d", ref)
	}
	if len(e.mail.Messages()) != 1 {
		t.Fatalf("email %d", len(e.mail.Messages()))
	}
}

func TestProviderErrorFailsRefundAndFreesRemaining(t *testing.T) {
	e := newEnv(t)
	var fail atomic.Bool
	fail.Store(true)
	e.prov.RefundFn = func(_ context.Context, r payment.RefundRequest) (payment.RefundResult, error) {
		if fail.Load() {
			return payment.RefundResult{}, errors.New("ditolak provider")
		}
		return payment.RefundResult{Reference: "OK", Status: payment.RefundSucceeded}, nil
	}
	id, item, v := e.newOrder(t, "paid", 1)
	r, err := e.svc.Create(ctx, in(id, 110000, refund.RestockItem{OrderItemID: item, Quantity: 1}))
	if err != nil || r.Status != "failed" {
		t.Fatalf("%+v %v", r, err)
	}
	if st, pay, ref := e.orderState(t, id); st != "paid" || pay != "paid" || ref != 0 || e.stock(t, v) != 9 {
		t.Fatalf("tidak ada efek lain: %s %s %d stok %d", st, pay, ref, e.stock(t, v))
	}
	if n := scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='refund_failed'`, id); n != 1 {
		t.Errorf("event refund_failed %d", n)
	}
	if len(e.mail.Messages()) != 0 {
		t.Error("refund gagal tidak mengirim email")
	}
	fail.Store(false)
	if r, err = e.svc.Create(ctx, in(id, 110000, refund.RestockItem{OrderItemID: item, Quantity: 1})); err != nil || r.Status != "succeeded" {
		t.Fatalf("sisa harus kembali: %+v %v", r, err)
	}
	if e.stock(t, v) != 10 {
		t.Fatalf("stok %d", e.stock(t, v))
	}
}

func TestProviderTimeoutLeavesRefundPending(t *testing.T) {
	e := newEnv(t)
	e.prov.RefundFn = func(context.Context, payment.RefundRequest) (payment.RefundResult, error) {
		return payment.RefundResult{}, context.DeadlineExceeded
	}
	id, _, _ := e.newOrder(t, "paid", 1)
	r, err := e.svc.Create(ctx, in(id, 5000))
	if err != nil || r.Status != "pending" {
		t.Fatalf("hasil tidak pasti harus pending: %+v %v", r, err)
	}
}

func TestRefundFromReturn(t *testing.T) {
	e := newEnv(t)
	id, item, v := e.newOrder(t, "delivered", 1)
	rid := testutil.MakeReturn(t, e.pool, id, "received")
	if _, err := e.svc.Create(ctx, refund.CreateInput{OrderID: id, Amount: 1000, Reason: "Retur", AdminUserID: "a1", ReturnRequestID: &rid,
		Restock: []refund.RestockItem{{OrderItemID: item, Quantity: 1}}}); !errors.Is(err, refund.ErrRestockWithReturn) {
		t.Fatalf("restock dengan retur: %v", err)
	}
	// satu retur aktif per order, jadi retur yang salah dibuat di order lain
	other, _, _ := e.newOrder(t, "delivered", 1)
	foreign := testutil.MakeReturn(t, e.pool, other, "received")
	approved := testutil.MakeReturn(t, e.pool, id, "rejected") // milik order ini tetapi bukan received
	for name, bad := range map[string]int64{"bukan received": approved, "milik order lain": foreign, "tidak ada": 999999} {
		if _, err := e.svc.Create(ctx, refund.CreateInput{OrderID: id, Amount: 1000, Reason: "Retur", AdminUserID: "a1", ReturnRequestID: &bad}); !errors.Is(err, refund.ErrReturnNotReceived) {
			t.Errorf("%s: %v", name, err)
		}
	}

	// pending: retur belum refunded dan tidak boleh ada refund kedua untuk retur yang sama
	e.prov.RefundFn = pending(t)
	r, err := e.svc.Create(ctx, refund.CreateInput{OrderID: id, Amount: 50000, Reason: "Retur", AdminUserID: "a1", ReturnRequestID: &rid})
	if err != nil || r.Status != "pending" {
		t.Fatalf("%+v %v", r, err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, rid) != "received" {
		t.Fatal("retur harus tetap received sebelum refund succeeded")
	}
	if _, err := e.svc.Create(ctx, refund.CreateInput{OrderID: id, Amount: 1000, Reason: "Retur", AdminUserID: "a1", ReturnRequestID: &rid}); !errors.Is(err, refund.ErrReturnRefundExists) {
		t.Fatalf("refund ganda untuk retur: %v", err)
	}
	if err := e.svc.Finalize(ctx, r.ID, "succeeded"); err != nil {
		t.Fatal(err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, rid) != "refunded" ||
		!scan[bool](t, e.pool, `SELECT refunded_at IS NOT NULL FROM return_requests WHERE id=$1`, rid) {
		t.Fatal("retur harus refunded setelah refund succeeded")
	}
	if scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='return_refunded'`, id) != 1 {
		t.Error("event return_refunded")
	}
	if len(e.mail.Messages()) != 2 {
		t.Errorf("email refund dan retur: %d", len(e.mail.Messages()))
	}
	if e.stock(t, v) != 9 {
		t.Errorf("refund dari retur tidak me-restock: stok %d", e.stock(t, v))
	}
}

func TestCancelAndRefundRestocksAllRemaining(t *testing.T) {
	e := newEnv(t)
	v1 := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	v2 := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	id := testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: "paid", Items: []testutil.ItemOpts{{VariantID: v1, Quantity: 2}, {VariantID: v2, Quantity: 1}}})
	// refund sebagian dengan restock 1 unit v1 dulu: sisa restock v1 = 1
	item1 := scan[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1 AND variant_id=$2`, id, v1)
	if _, err := e.svc.Create(ctx, in(id, 20000, refund.RestockItem{OrderItemID: item1, Quantity: 1})); err != nil {
		t.Fatal(err)
	}
	r, err := e.svc.CancelAndRefund(ctx, id, "Pelanggan membatalkan", "a1")
	if err != nil || r.Status != "succeeded" || r.Amount != 310000-20000 {
		t.Fatalf("%+v %v", r, err)
	}
	if st, pay, ref := e.orderState(t, id); st != "refunded" || pay != "refunded" || ref != 310000 {
		t.Fatalf("%s %s %d", st, pay, ref)
	}
	if e.stock(t, v1) != 10 || e.stock(t, v2) != 10 {
		t.Fatalf("stok semua item harus kembali: %d %d", e.stock(t, v1), e.stock(t, v2))
	}
	if n := scan[int](t, e.pool, `SELECT count(*) FROM order_items WHERE order_id=$1 AND restocked_qty=quantity`, id); n != 2 {
		t.Fatalf("restocked_qty penuh: %d", n)
	}
	for _, st := range []string{"shipped", "delivered", "pending_payment"} {
		oid, _, _ := e.newOrder(t, st, 1)
		if _, err := e.svc.CancelAndRefund(ctx, oid, "Pelanggan membatalkan", "a1"); !errors.Is(err, refund.ErrInvalidOrderState) {
			t.Errorf("%s: %v", st, err)
		}
	}
}

func TestRefundConcurrentLockOrder(t *testing.T) {
	// Refund konkuren pada dua order yang berbagi varian tidak boleh deadlock (urutan lock order → varian naik).
	e := newEnv(t)
	v1 := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 20})
	v2 := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 20})
	var ids [2]int64
	var items [2][2]int64
	for i := range ids {
		ids[i] = testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: "paid", Items: []testutil.ItemOpts{{VariantID: v1, Quantity: 1}, {VariantID: v2, Quantity: 1}}})
		rows, err := e.pool.Query(ctx, `SELECT id FROM order_items WHERE order_id=$1 ORDER BY id`, ids[i])
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; rows.Next(); j++ {
			_ = rows.Scan(&items[i][j])
		}
		rows.Close()
	}
	var wg sync.WaitGroup
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// urutan restock sengaja terbalik pada order kedua
			a, b := items[i][0], items[i][1]
			if i == 1 {
				a, b = b, a
			}
			if _, err := e.svc.Create(ctx, in(ids[i], 1000, refund.RestockItem{OrderItemID: a, Quantity: 1}, refund.RestockItem{OrderItemID: b, Quantity: 1})); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if e.stock(t, v1) != 20 || e.stock(t, v2) != 20 {
		t.Fatalf("stok %d %d", e.stock(t, v1), e.stock(t, v2))
	}
}
