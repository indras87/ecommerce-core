package returns_test

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/returns"
)

func TestApproveFromRequested(t *testing.T) {
	e := newEnv(t)
	id, orderID, _ := e.submitted(t)
	before := len(e.mail.Messages())
	if err := e.svc.Approve(ctx, id, " Silakan kirim barang ", "a1"); err != nil {
		t.Fatal(err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "approved" ||
		scan[string](t, e.pool, `SELECT admin_note FROM return_requests WHERE id=$1`, id) != "Silakan kirim barang" ||
		!scan[bool](t, e.pool, `SELECT approved_at IS NOT NULL FROM return_requests WHERE id=$1`, id) ||
		scan[string](t, e.pool, `SELECT data->>'adminUserId' FROM order_events WHERE order_id=$1 AND event_type='return_approved'`, orderID) != "a1" {
		t.Error("data approve")
	}
	if m := e.mail.Messages(); len(m) != before+1 || !strings.Contains(m[before].Subject, "disetujui") || !strings.Contains(m[before].HTML, "Silakan kirim barang") {
		t.Errorf("email: %+v", m)
	}
	for _, from := range []string{"approved", "shipped_back", "received", "refunded", "rejected", "cancelled"} {
		e.setStatus(t, id, from)
		if err := e.svc.Approve(ctx, id, "", "a1"); !errors.Is(err, returns.ErrInvalidState) {
			t.Errorf("approve dari %s: %v", from, err)
		}
		if err := e.svc.Reject(ctx, id, "Foto tidak sesuai", "a1"); !errors.Is(err, returns.ErrInvalidState) {
			t.Errorf("reject dari %s: %v", from, err)
		}
	}
	if err := e.svc.Approve(ctx, 999999, "", "a1"); !errors.Is(err, returns.ErrNotFound) {
		t.Errorf("tidak ada: %v", err)
	}
}

func TestApproveNoteOptional(t *testing.T) {
	e := newEnv(t)
	id, _, _ := e.submitted(t)
	if err := e.svc.Approve(ctx, id, "", "a1"); err != nil {
		t.Fatal(err)
	}
	if scan[*string](t, e.pool, `SELECT admin_note FROM return_requests WHERE id=$1`, id) != nil {
		t.Error("catatan kosong disimpan sebagai NULL")
	}
	id2, _, _ := e.submitted(t)
	var ie *order.InputError
	if err := e.svc.Approve(ctx, id2, strings.Repeat("a", 501), "a1"); !errors.As(err, &ie) {
		t.Errorf("catatan 501: %v", err)
	}
	if err := e.svc.Approve(ctx, id2, "a\x00b", "a1"); !errors.As(err, &ie) {
		t.Errorf("catatan NUL: %v", err)
	}
}

func TestRejectRequiresNote(t *testing.T) {
	e := newEnv(t)
	id, orderID, itemA := e.submitted(t)
	var ie *order.InputError
	for _, note := range []string{"", "   ", "ab", strings.Repeat("a", 501), "a\x00bc"} {
		if err := e.svc.Reject(ctx, id, note, "a1"); !errors.As(err, &ie) {
			t.Errorf("catatan %q: %v", note, err)
		}
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "requested" {
		t.Fatal("status tidak boleh berubah")
	}
	if err := e.svc.Reject(ctx, id, "Foto tidak sesuai", "a1"); err != nil {
		t.Fatal(err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "rejected" ||
		!scan[bool](t, e.pool, `SELECT rejected_at IS NOT NULL FROM return_requests WHERE id=$1`, id) ||
		scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='return_rejected'`, orderID) != 1 {
		t.Error("data reject")
	}
	if m := e.mail.Messages(); !strings.Contains(m[len(m)-1].Subject, "ditolak") {
		t.Errorf("email: %+v", m[len(m)-1])
	}
	if _, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 1)); err != nil {
		t.Errorf("setelah ditolak boleh ajukan lagi: %v", err)
	}
}

func TestReviewConcurrentApproveReject(t *testing.T) {
	e := newEnv(t)
	id, _, _ := e.submitted(t)
	errs := make([]error, 6)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if i%2 == 0 {
				errs[i] = e.svc.Approve(ctx, id, "", "a1")
			} else {
				errs[i] = e.svc.Reject(ctx, id, "Foto tidak sesuai", "a1")
			}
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
	if ok != 1 {
		t.Fatalf("hanya satu keputusan yang boleh menang: %d", ok)
	}
}

func TestAdminGetSuggestsRefund(t *testing.T) {
	e := newEnv(t)
	id, orderID, _ := e.submitted(t) // item A: harga 100000, retur qty 2; order subtotal 400000, ongkir 10000
	if _, err := e.pool.Exec(ctx, `UPDATE orders SET item_discount=40000, total=370000 WHERE id=$1`, orderID); err != nil {
		t.Fatal(err)
	}
	d, err := e.svc.AdminGet(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	// 100000 × 2 × (400000 − 40000) / 400000 = 180000
	if d.SuggestedRefund != 180000 || d.CustomerEmail != "u@x.id" || d.Order.Subtotal != 400000 || d.Order.ItemDiscount != 40000 || d.Order.Total != 370000 || d.Order.RefundableAmount != 370000 {
		t.Fatalf("%+v", d)
	}
	// refund pending mengurangi sisa dan membatasi saran
	if _, err := e.pool.Exec(ctx, `INSERT INTO refunds (order_id, payment_id, amount, reason, status, admin_user_id)
		SELECT $1, id, 300000, 'Refund sebelumnya', 'pending', 'a1' FROM payments WHERE order_id=$1`, orderID); err != nil {
		t.Fatal(err)
	}
	d, _ = e.svc.AdminGet(ctx, id)
	if d.Order.RefundableAmount != 70000 || d.SuggestedRefund != 70000 {
		t.Fatalf("sisa 70000: %+v", d)
	}
	if _, err := e.svc.AdminGet(ctx, 999999); !errors.Is(err, returns.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestListAdminFilter(t *testing.T) {
	e := newEnv(t)
	id1, _, _ := e.submitted(t)
	id2, _, _ := e.submitted(t)
	e.setStatus(t, id2, "approved")
	all, total, err := e.svc.ListAdmin(ctx, "", 20, 0)
	if err != nil || total != 2 || len(all) != 2 || all[0].CustomerEmail != "u@x.id" {
		t.Fatalf("%v %d %v", all, total, err)
	}
	if got, total, _ := e.svc.ListAdmin(ctx, "approved", 20, 0); total != 1 || len(got) != 1 || got[0].ID != id2 {
		t.Errorf("filter approved: %v", got)
	}
	if got, total, _ := e.svc.ListAdmin(ctx, "requested", 1, 0); total != 1 || len(got) != 1 || got[0].ID != id1 {
		t.Errorf("filter requested: %v", got)
	}
}
