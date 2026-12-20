package returns_test

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/returns"
)

// submitted membuat order dan satu retur requested milik u1.
func (e *env) submitted(t *testing.T) (returnID, orderID, itemA int64) {
	t.Helper()
	orderID, itemA, _, _, _ = e.newOrder(t, "u1")
	id, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 2))
	if err != nil {
		t.Fatal(err)
	}
	return id, orderID, itemA
}

func TestReturnCustomerOwnership404(t *testing.T) {
	e := newEnv(t)
	id, _, _ := e.submitted(t)
	if _, err := e.svc.Get(ctx, "u2", id); !errors.Is(err, returns.ErrNotFound) {
		t.Errorf("Get: %v", err)
	}
	if err := e.svc.Cancel(ctx, "u2", id); !errors.Is(err, returns.ErrNotFound) {
		t.Errorf("Cancel: %v", err)
	}
	if err := e.svc.ShipBack(ctx, "u2", id, "JNE", "JNE123"); !errors.Is(err, returns.ErrNotFound) {
		t.Errorf("ShipBack: %v", err)
	}
	// 404 mendahului 409: retur orang lain yang sudah approved tetap 404
	e.setStatus(t, id, "approved")
	if err := e.svc.ShipBack(ctx, "u2", id, "JNE", "JNE123"); !errors.Is(err, returns.ErrNotFound) {
		t.Errorf("ShipBack approved milik orang lain: %v", err)
	}
	if err := e.svc.Cancel(ctx, "u1", 999999); !errors.Is(err, returns.ErrNotFound) {
		t.Errorf("tidak ada: %v", err)
	}
	if list, total, err := e.svc.ListByUser(ctx, "u2", 20, 0); err != nil || total != 0 || len(list) != 0 {
		t.Errorf("daftar u2: %v %d %v", list, total, err)
	}
	if st := scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id); st != "approved" {
		t.Errorf("status berubah: %s", st)
	}
}

func TestReturnCancelOnlyFromRequested(t *testing.T) {
	e := newEnv(t)
	id, orderID, itemA := e.submitted(t)
	for _, st := range []string{"approved", "shipped_back", "received", "refunded", "rejected", "cancelled"} {
		e.setStatus(t, id, st)
		if err := e.svc.Cancel(ctx, "u1", id); !errors.Is(err, returns.ErrInvalidState) {
			t.Errorf("dari %s: %v", st, err)
		}
		if got := scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id); got != st {
			t.Errorf("status berubah dari %s ke %s", st, got)
		}
	}
	e.setStatus(t, id, "requested")
	if err := e.svc.Cancel(ctx, "u1", id); err != nil {
		t.Fatal(err)
	}
	if !scan[bool](t, e.pool, `SELECT cancelled_at IS NOT NULL FROM return_requests WHERE id=$1`, id) ||
		scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='return_cancelled'`, orderID) != 1 {
		t.Error("cancelled_at dan event return_cancelled")
	}
	// setelah dibatalkan, order boleh mengajukan retur baru
	if _, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 1)); err != nil {
		t.Fatalf("ajukan ulang: %v", err)
	}
}

func TestShipBackOnlyFromApproved(t *testing.T) {
	e := newEnv(t)
	id, orderID, _ := e.submitted(t)
	if err := e.svc.ShipBack(ctx, "u1", id, "JNE", "JNE1234567890"); !errors.Is(err, returns.ErrInvalidState) {
		t.Fatalf("dari requested: %v", err)
	}
	e.setStatus(t, id, "approved")
	if err := e.svc.ShipBack(ctx, "u1", id, " JNE ", "JNE-123"); err != nil {
		t.Fatal(err)
	}
	var courier, tracking string
	if err := e.pool.QueryRow(ctx, `SELECT return_courier, return_tracking_number FROM return_requests WHERE id=$1`, id).Scan(&courier, &tracking); err != nil {
		t.Fatal(err)
	}
	if courier != "JNE" || tracking != "JNE-123" ||
		scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "shipped_back" ||
		!scan[bool](t, e.pool, `SELECT shipped_back_at IS NOT NULL FROM return_requests WHERE id=$1`, id) ||
		scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='return_shipped_back'`, orderID) != 1 {
		t.Errorf("hasil ship-back: %q %q", courier, tracking)
	}
	if err := e.svc.ShipBack(ctx, "u1", id, "JNE", "JNE-123"); !errors.Is(err, returns.ErrInvalidState) {
		t.Fatalf("ulang: %v", err)
	}
}

func TestShipBackValidation(t *testing.T) {
	e := newEnv(t)
	id, _, _ := e.submitted(t)
	e.setStatus(t, id, "approved")
	for name, c := range map[string][2]string{
		"kurir 1 huruf": {"J", "JNE123"}, "kurir kosong": {"  ", "JNE123"}, "kurir 51": {strings.Repeat("a", 51), "JNE123"},
		"resi 2": {"JNE", "ab"}, "resi 51": {"JNE", strings.Repeat("1", 51)}, "resi spasi": {"JNE", "JNE 123"},
		"resi simbol": {"JNE", "JNE_123;"}, "kurir NUL": {"JN\x00E", "JNE123"}, "resi UTF-8 salah": {"JNE", "JNE\xff\xfe123"},
	} {
		var ie *order.InputError
		if err := e.svc.ShipBack(ctx, "u1", id, c[0], c[1]); !errors.As(err, &ie) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "approved" {
		t.Error("status tidak boleh berubah")
	}
}

func TestReturnCancelConcurrent(t *testing.T) {
	e := newEnv(t)
	id, orderID, _ := e.submitted(t)
	const workers = 6
	errs := make([]error, workers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = e.svc.Cancel(ctx, "u1", id)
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
	if ok != 1 || scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='return_cancelled'`, orderID) != 1 {
		t.Fatalf("ok=%d", ok)
	}
}

func TestReturnDetailAndList(t *testing.T) {
	e := newEnv(t)
	id, orderID, itemA := e.submitted(t)
	d, err := e.svc.Get(ctx, "u1", id)
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != id || d.OrderID != orderID || d.Status != "requested" || d.Reason != "damaged" || len(d.PhotoURLs) != 1 ||
		d.AdminNote != nil || d.Courier != nil || d.TrackingNumber != nil || len(d.Items) != 1 ||
		d.Items[0].OrderItemID != itemA || d.Items[0].Quantity != 2 || d.Items[0].Name == "" || d.Items[0].Size == "" ||
		d.Timestamps.RequestedAt.IsZero() || d.Timestamps.ApprovedAt != nil || d.Timestamps.CancelledAt != nil {
		t.Errorf("detail: %+v", d)
	}
	list, total, err := e.svc.ListByUser(ctx, "u1", 20, 0)
	if err != nil || total != 1 || len(list) != 1 || list[0].ID != id || list[0].OrderID != orderID || list[0].Status != "requested" {
		t.Errorf("daftar: %+v %d %v", list, total, err)
	}
	if list, _, _ := e.svc.ListByUser(ctx, "u1", 20, 5); list == nil || len(list) != 0 {
		t.Errorf("offset melewati total harus daftar kosong: %v", list)
	}
}
