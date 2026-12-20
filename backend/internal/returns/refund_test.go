package returns_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/returns"
)

// received membawa retur dua item (A qty 2, B qty 1; harga 100000, diskon barang 40000) sampai received dengan restock semua.
// Subtotal 400000, total 370000, saran refund = 300000 × 360000 / 400000 = 270000.
func (e *env) received(t *testing.T) (returnID, orderID, varA, varB int64) {
	t.Helper()
	var riA, riB int64
	returnID, orderID, _, _, varA, varB, riA, riB = e.shippedBack(t)
	if _, err := e.pool.Exec(ctx, `UPDATE orders SET item_discount=40000, total=370000 WHERE id=$1`, orderID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `UPDATE payments SET amount=370000, provider=$2 WHERE order_id=$1`, orderID, e.pay.Name()); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Receive(ctx, returnID, []returns.Decision{{riA, true}, {riB, true}}, "a1"); err != nil {
		t.Fatal(err)
	}
	return
}

func (e *env) orderStatus(t *testing.T, id int64) string {
	return scan[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, id)
}

func TestReturnFullFlow(t *testing.T) {
	e := newEnv(t)
	// pengajuan → setujui → resi → terima → refund
	orderID, itemA, _, varA, _ := e.newOrder(t, "u1")
	id, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 2))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.svc.Approve(ctx, id, "Silakan kirim barang", "a1"); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.ShipBack(ctx, "u1", id, "JNE", "JNE123456"); err != nil {
		t.Fatal(err)
	}
	ri := scan[int64](t, e.pool, `SELECT id FROM return_request_items WHERE return_request_id=$1`, id)
	if err := e.svc.Receive(ctx, id, []returns.Decision{{ri, true}}, "a1"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(ctx, `UPDATE payments SET provider=$2 WHERE order_id=$1`, orderID, e.pay.Name()); err != nil {
		t.Fatal(err)
	}
	stockAfterReceive := e.stock(t, varA)

	// total order 310000 (3 × 100000 + 1 × 100000 + ongkir 10000 = 410000); saran 200000 untuk 2 unit tanpa diskon
	d, err := e.svc.AdminGet(ctx, id)
	if err != nil || d.SuggestedRefund != 200000 {
		t.Fatalf("saran: %+v %v", d, err)
	}
	res, err := e.svc.RefundReturn(ctx, id, nil, "", "a1")
	if err != nil || res.Status != "succeeded" || res.Amount != 200000 || res.Reason != "Retur #"+strconv.FormatInt(id, 10) {
		t.Fatalf("%+v %v", res, err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "refunded" || !scan[bool](t, e.pool, `SELECT refunded_at IS NOT NULL FROM return_requests WHERE id=$1`, id) {
		t.Fatal("retur harus refunded")
	}
	if e.orderStatus(t, orderID) != "delivered" || scan[string](t, e.pool, `SELECT status FROM payments WHERE order_id=$1`, orderID) != "partially_refunded" {
		t.Error("order tetap delivered selama refund belum melunasi total")
	}
	if scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='return_refunded'`, orderID) != 1 {
		t.Error("event return_refunded")
	}
	msgs := e.mail.Messages()
	var got []string
	for _, m := range msgs {
		got = append(got, m.Subject)
	}
	if len(msgs) != 5 || !strings.Contains(strings.Join(got, "|"), "Refund order") || !strings.Contains(got[len(got)-1], "Refund retur") {
		t.Errorf("email: %v", got)
	}
	if e.stock(t, varA) != stockAfterReceive {
		t.Errorf("refund tidak boleh me-restock lagi: %d → %d", stockAfterReceive, e.stock(t, varA))
	}
}

func TestReturnRefundFullTotalRefundsOrder(t *testing.T) {
	e := newEnv(t)
	id, orderID, _, _ := e.received(t)
	amount := int64(370000)
	if _, err := e.svc.RefundReturn(ctx, id, &amount, "Retur disetujui", "a1"); err != nil {
		t.Fatal(err)
	}
	if e.orderStatus(t, orderID) != "refunded" || scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "refunded" {
		t.Fatal("order dan retur refunded")
	}
}

func TestReturnRefundSuggestionDefault(t *testing.T) {
	e := newEnv(t)
	id, _, _, _ := e.received(t)
	res, err := e.svc.RefundReturn(ctx, id, nil, "", "a1")
	if err != nil || res.Amount != 270000 {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestReturnRefundPendingThenFinalize(t *testing.T) {
	e := newEnv(t)
	e.pay.RefundFn = func(_ context.Context, r payment.RefundRequest) (payment.RefundResult, error) {
		return payment.RefundResult{Reference: "MID-" + r.RefundKey, Status: payment.RefundPending}, nil
	}
	id, orderID, varA, _ := e.received(t)
	stock := e.stock(t, varA)
	res, err := e.svc.RefundReturn(ctx, id, nil, "", "a1")
	if err != nil || res.Status != "pending" {
		t.Fatalf("%+v %v", res, err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "received" {
		t.Fatal("retur harus tetap received selama refund pending")
	}
	if _, err := e.svc.RefundReturn(ctx, id, nil, "", "a1"); !errors.Is(err, returns.ErrRefundExists) {
		t.Fatalf("refund kedua saat pending: %v", err)
	}
	if err := e.svc.Refunds.Finalize(ctx, res.ID, "succeeded"); err != nil {
		t.Fatal(err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "refunded" || e.orderStatus(t, orderID) != "delivered" || e.stock(t, varA) != stock {
		t.Fatal("setelah finalize: retur refunded, stok tetap")
	}
	if err := e.svc.Refunds.Finalize(ctx, res.ID, "succeeded"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.RefundReturn(ctx, id, nil, "", "a1"); !errors.Is(err, returns.ErrInvalidState) {
		t.Fatalf("retur sudah refunded: %v", err)
	}
}

func TestReturnRefundDoesNotRestockAgain(t *testing.T) {
	e := newEnv(t)
	id, _, varA, varB := e.received(t)
	a, b := e.stock(t, varA), e.stock(t, varB)
	if _, err := e.svc.RefundReturn(ctx, id, nil, "", "a1"); err != nil {
		t.Fatal(err)
	}
	if e.stock(t, varA) != a || e.stock(t, varB) != b {
		t.Fatalf("stok berubah: A %d→%d B %d→%d", a, e.stock(t, varA), b, e.stock(t, varB))
	}
	if scan[int](t, e.pool, `SELECT count(*) FROM inventory_movements WHERE reason='refund_restock'`) != 0 {
		t.Error("tidak boleh ada movement refund_restock")
	}
}

func TestReturnRefundErrors(t *testing.T) {
	e := newEnv(t)
	id, _, _, _ := e.received(t)
	over := int64(370001)
	if _, err := e.svc.RefundReturn(ctx, id, &over, "", "a1"); !errors.Is(err, returns.ErrRefundExceeds) {
		t.Errorf("melebihi sisa: %v", err)
	}
	zero := int64(0)
	var ie *order.InputError
	if _, err := e.svc.RefundReturn(ctx, id, &zero, "", "a1"); !errors.As(err, &ie) {
		t.Errorf("amount nol: %v", err)
	}
	if _, err := e.svc.RefundReturn(ctx, 999999, nil, "", "a1"); !errors.Is(err, returns.ErrNotFound) {
		t.Errorf("tidak ada: %v", err)
	}
	for _, st := range []string{"requested", "approved", "shipped_back", "refunded", "rejected", "cancelled"} {
		e.setStatus(t, id, st)
		if _, err := e.svc.RefundReturn(ctx, id, nil, "", "a1"); !errors.Is(err, returns.ErrInvalidState) {
			t.Errorf("dari %s: %v", st, err)
		}
	}
	if scan[int](t, e.pool, `SELECT count(*) FROM refunds`) != 0 || len(e.pay.RefundCalls()) != 0 {
		t.Error("penolakan tidak boleh membuat refund atau memanggil provider")
	}
}

func TestReturnRefundProviderFailureAllowsRetry(t *testing.T) {
	e := newEnv(t)
	fail := true
	e.pay.RefundFn = func(_ context.Context, r payment.RefundRequest) (payment.RefundResult, error) {
		if fail {
			return payment.RefundResult{}, errors.New("ditolak")
		}
		return payment.RefundResult{Reference: "OK", Status: payment.RefundSucceeded}, nil
	}
	id, _, _, _ := e.received(t)
	res, err := e.svc.RefundReturn(ctx, id, nil, "", "a1")
	if err != nil || res.Status != "failed" {
		t.Fatalf("%+v %v", res, err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "received" {
		t.Fatal("retur tetap received setelah refund gagal")
	}
	fail = false
	if res, err = e.svc.RefundReturn(ctx, id, nil, "", "a1"); err != nil || res.Status != "succeeded" {
		t.Fatalf("coba lagi: %+v %v", res, err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "refunded" {
		t.Fatal("retur refunded")
	}
}
