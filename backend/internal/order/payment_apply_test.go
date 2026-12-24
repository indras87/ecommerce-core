package order_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/testutil"
)

var payNow = time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)

func paySvc(pool *pgxpool.Pool) (*order.Service, *mail.Fake) {
	m := &mail.Fake{}
	svc := order.NewService(pool, func() time.Time { return payNow }, 0)
	svc.Mailer = m
	return svc, m
}

// payRef mengembalikan referensi dan jumlah pembayaran milik order.
func payRef(t *testing.T, pool *pgxpool.Pool, orderID int64) (string, int64) {
	t.Helper()
	var ref string
	var amount int64
	if err := pool.QueryRow(ctx, `SELECT reference, amount FROM payments WHERE order_id=$1`, orderID).Scan(&ref, &amount); err != nil {
		t.Fatal(err)
	}
	return ref, amount
}

func notif(ref string, amount int64, status string) payment.Notification {
	return payment.Notification{Kind: payment.KindPayment, Reference: ref, Status: status, Amount: amount, Raw: []byte(`{"s":"` + status + `"}`)}
}

func eventCount(t *testing.T, pool *pgxpool.Pool, orderID int64, typ string) int {
	return scan[int](t, pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type=$2`, orderID, typ)
}

func TestApplyPaymentPaid(t *testing.T) {
	pool := testutil.NewDB(t)
	orderID, v1, v2 := pendingOrder(t, pool)
	svc, m := paySvc(pool)
	ref, amount := payRef(t, pool, orderID)

	out, err := svc.ApplyPayment(ctx, "dummy", notif(ref, amount, "paid"))
	if err != nil || out != order.Applied {
		t.Fatalf("got %v %v", out, err)
	}
	if got := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID); got != "paid" {
		t.Errorf("order %q", got)
	}
	if got := scan[string](t, pool, `SELECT status FROM payments WHERE order_id=$1`, orderID); got != "paid" {
		t.Errorf("payment %q", got)
	}
	if got := scan[time.Time](t, pool, `SELECT paid_at FROM payments WHERE order_id=$1`, orderID); !got.Equal(payNow) {
		t.Errorf("paid_at %v", got)
	}
	if got := scan[string](t, pool, `SELECT raw_payload->>'s' FROM payments WHERE order_id=$1`, orderID); got != "paid" {
		t.Errorf("raw_payload %q", got)
	}
	if eventCount(t, pool, orderID, "payment_paid") != 1 {
		t.Error("event payment_paid harus satu")
	}
	if stockOf(t, pool, v1) != 7 || stockOf(t, pool, v2) != 8 {
		t.Error("stok tidak boleh berubah saat paid")
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NULL`); n != 1 {
		t.Errorf("voucher tidak boleh dilepas: %d", n)
	}
	msgs := m.Messages()
	if len(msgs) != 1 || msgs[0].To != "u@x.id" {
		t.Fatalf("email: %+v", msgs)
	}
}

func TestApplyPaymentErrors(t *testing.T) {
	pool := testutil.NewDB(t)
	orderID, _, _ := pendingOrder(t, pool)
	svc, m := paySvc(pool)
	ref, amount := payRef(t, pool, orderID)

	if _, err := svc.ApplyPayment(ctx, "dummy", notif("PAY-NOPE", amount, "paid")); !errors.Is(err, order.ErrPaymentNotFound) {
		t.Errorf("referensi tak dikenal: %v", err)
	}
	if _, err := svc.ApplyPayment(ctx, "provider-lain", notif(ref, amount, "paid")); !errors.Is(err, order.ErrPaymentNotFound) {
		t.Errorf("provider berbeda: %v", err)
	}
	for _, bad := range []int64{amount - 1, amount + 1, 0} {
		for _, st := range []string{"paid", "failed", "expired"} {
			if _, err := svc.ApplyPayment(ctx, "dummy", notif(ref, bad, st)); !errors.Is(err, order.ErrAmountMismatch) {
				t.Errorf("amount %d status %s: %v", bad, st, err)
			}
		}
	}
	for _, st := range []string{"refunded", "partially_refunded", "", "bogus"} {
		if _, err := svc.ApplyPayment(ctx, "dummy", notif(ref, amount, st)); !errors.Is(err, order.ErrInvalidNotification) {
			t.Errorf("status %q: %v", st, err)
		}
	}
	if got := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID); got != "pending_payment" {
		t.Errorf("order berubah: %q", got)
	}
	if len(m.Messages()) != 0 {
		t.Error("tidak boleh ada email")
	}
}

func TestApplyPaymentFailedAndExpiredCancel(t *testing.T) {
	for _, st := range []string{"failed", "expired"} {
		t.Run(st, func(t *testing.T) {
			pool := testutil.NewDB(t)
			orderID, v1, v2 := pendingOrder(t, pool)
			svc, m := paySvc(pool)
			ref, amount := payRef(t, pool, orderID)

			out, err := svc.ApplyPayment(ctx, "dummy", notif(ref, amount, st))
			if err != nil || out != order.Applied {
				t.Fatalf("got %v %v", out, err)
			}
			if got := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID); got != "cancelled" {
				t.Errorf("order %q", got)
			}
			if got := scan[string](t, pool, `SELECT status FROM payments WHERE order_id=$1`, orderID); got != st {
				t.Errorf("payment %q", got)
			}
			if stockOf(t, pool, v1) != 10 || stockOf(t, pool, v2) != 10 {
				t.Errorf("stok %d %d", stockOf(t, pool, v1), stockOf(t, pool, v2))
			}
			if n := scan[int](t, pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NOT NULL`); n != 1 {
				t.Errorf("redemption dilepas %d", n)
			}
			if eventCount(t, pool, orderID, "payment_"+st) != 1 || eventCount(t, pool, orderID, "order_cancelled") != 1 {
				t.Error("event payment_* dan order_cancelled harus masing-masing satu")
			}
			if len(m.Messages()) != 0 {
				t.Error("tidak ada email untuk pembayaran gagal")
			}
			// notifikasi ulang: diabaikan, stok tidak bertambah lagi
			if out, err := svc.ApplyPayment(ctx, "dummy", notif(ref, amount, st)); err != nil || out != order.Ignored {
				t.Errorf("ulang: %v %v", out, err)
			}
			if stockOf(t, pool, v1) != 10 {
				t.Error("stok bertambah dua kali")
			}
		})
	}
}

func TestApplyPaymentDuplicateAndRegressIgnored(t *testing.T) {
	pool := testutil.NewDB(t)
	orderID, _, _ := pendingOrder(t, pool)
	svc, m := paySvc(pool)
	ref, amount := payRef(t, pool, orderID)

	if out, err := svc.ApplyPayment(ctx, "dummy", notif(ref, amount, "paid")); err != nil || out != order.Applied {
		t.Fatal(out, err)
	}
	for _, st := range []string{"paid", "pending", "failed", "expired"} {
		if out, err := svc.ApplyPayment(ctx, "dummy", notif(ref, amount, st)); err != nil || out != order.Ignored {
			t.Errorf("%s setelah paid: %v %v", st, out, err)
		}
	}
	if got := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID); got != "paid" {
		t.Errorf("order %q", got)
	}
	if len(m.Messages()) != 1 || eventCount(t, pool, orderID, "payment_paid") != 1 {
		t.Errorf("email %d, event %d", len(m.Messages()), eventCount(t, pool, orderID, "payment_paid"))
	}
}

func TestApplyPaymentPaidAfterCancelRecorded(t *testing.T) {
	pool := testutil.NewDB(t)
	orderID, v1, _ := pendingOrder(t, pool)
	svc, m := paySvc(pool)
	ref, amount := payRef(t, pool, orderID)
	if ok, err := svc.CancelUnpaid(ctx, orderID, "expired", "x"); err != nil || !ok {
		t.Fatal(ok, err)
	}

	for i := 0; i < 2; i++ {
		if out, err := svc.ApplyPayment(ctx, "dummy", notif(ref, amount, "paid")); err != nil || out != order.Ignored {
			t.Fatalf("putaran %d: %v %v", i, out, err)
		}
	}
	if got := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID); got != "cancelled" {
		t.Errorf("order harus tetap cancelled: %q", got)
	}
	if got := scan[string](t, pool, `SELECT status FROM payments WHERE order_id=$1`, orderID); got != "paid" {
		t.Errorf("payment %q", got)
	}
	if eventCount(t, pool, orderID, "payment_after_cancel") != 1 {
		t.Errorf("event payment_after_cancel harus tepat satu")
	}
	if stockOf(t, pool, v1) != 10 {
		t.Error("stok tidak boleh berubah lagi")
	}
	if len(m.Messages()) != 0 {
		t.Error("tidak ada email konfirmasi untuk order batal")
	}
}

// Notifikasi paid yang sama berulang dan bersamaan: tepat satu yang Applied, satu email, satu event.
// Uji mutasi: hapus "FOR UPDATE" dari GetOrderForUpdate dan GetPaymentForUpdate (lock order saja sudah
// menserialkan, jadi keduanya harus dihapus); test ini harus gagal (applied 9). Sudah dicoba.
func TestApplyPaymentConcurrentDuplicatePaid(t *testing.T) {
	pool := testutil.NewDB(t)
	svc, m := paySvc(pool)
	const rounds, workers = 15, 10
	for r := 0; r < rounds; r++ {
		v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
		orderID := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{Items: []testutil.ItemOpts{{VariantID: v, Quantity: 1}}})
		ref, amount := payRef(t, pool, orderID)
		before := len(m.Messages())

		outs := make([]order.Outcome, workers)
		errs := make([]error, workers)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				outs[i], errs[i] = svc.ApplyPayment(ctx, "dummy", notif(ref, amount, "paid"))
			}()
		}
		close(start)
		wg.Wait()
		applied := 0
		for i := range workers {
			if errs[i] != nil {
				t.Fatalf("worker %d: %v", i, errs[i])
			}
			if outs[i] == order.Applied {
				applied++
			}
		}
		if applied != 1 || eventCount(t, pool, orderID, "payment_paid") != 1 || len(m.Messages())-before != 1 {
			t.Fatalf("putaran %d: applied %d, event %d, email %d", r, applied, eventCount(t, pool, orderID, "payment_paid"), len(m.Messages())-before)
		}
	}
}

// Paid, failed/expired dan CancelUnpaid (jalur job) bersamaan untuk satu order: hasil akhir konsisten.
// Uji mutasi: hapus "FOR UPDATE" dari GetOrderForUpdate (orders.sql, lalu make sqlc); test ini harus gagal
// (stok kembali dua kali). Sudah dicoba: gagal dengan stok 16/14.
func TestApplyPaymentPaidVsFailedRace(t *testing.T) {
	pool := testutil.NewDB(t)
	const rounds, workers = 20, 10
	for r := 0; r < rounds; r++ {
		svc, m := paySvc(pool)
		v1 := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 10})
		v2 := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 10})
		code := fmt.Sprintf("RACE%d", r)
		testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: code, UsageLimit: 1})
		orderID := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{
			Items: []testutil.ItemOpts{{VariantID: v2, Quantity: 2}, {VariantID: v1, Quantity: 3}}, VoucherCode: code,
		})
		ref, amount := payRef(t, pool, orderID)

		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if i%4 == 3 { // jalur job kedaluwarsa: hanya mengunci order
					if _, err := svc.CancelUnpaid(ctx, orderID, "expired", "job"); err != nil {
						t.Errorf("worker %d: %v", i, err)
					}
					return
				}
				st := [...]string{"paid", "failed", "expired"}[i%4]
				if _, err := svc.ApplyPayment(ctx, "dummy", notif(ref, amount, st)); err != nil {
					t.Errorf("worker %d: %v", i, err)
				}
			}()
		}
		close(start)
		wg.Wait()

		status := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID)
		payStatus := scan[string](t, pool, `SELECT status FROM payments WHERE order_id=$1`, orderID)
		released := scan[int](t, pool, `SELECT count(*) FROM voucher_redemptions WHERE order_id=$1 AND released_at IS NOT NULL`, orderID)
		switch status {
		case "paid":
			if payStatus != "paid" || stockOf(t, pool, v1) != 7 || stockOf(t, pool, v2) != 8 || released != 0 ||
				len(m.Messages()) != 1 || eventCount(t, pool, orderID, "order_cancelled") != 0 {
				t.Fatalf("putaran %d paid tidak konsisten: payment %s stok %d/%d dilepas %d email %d",
					r, payStatus, stockOf(t, pool, v1), stockOf(t, pool, v2), released, len(m.Messages()))
			}
		case "cancelled":
			// paid yang kalah balapan dicatat sebagai payment_after_cancel (payment menjadi paid, order tetap batal).
			late := eventCount(t, pool, orderID, "payment_after_cancel")
			if (payStatus != "failed" && payStatus != "expired" && !(payStatus == "paid" && late == 1)) || (payStatus != "paid" && late != 0) || stockOf(t, pool, v1) != 10 || stockOf(t, pool, v2) != 10 ||
				released != 1 || len(m.Messages()) != 0 || eventCount(t, pool, orderID, "order_cancelled") != 1 ||
				scan[int](t, pool, `SELECT count(*) FROM inventory_movements WHERE order_id=$1 AND reason='order_released'`, orderID) != 2 {
				t.Fatalf("putaran %d cancelled tidak konsisten: payment %s stok %d/%d dilepas %d email %d",
					r, payStatus, stockOf(t, pool, v1), stockOf(t, pool, v2), released, len(m.Messages()))
			}
		default:
			t.Fatalf("status akhir %q", status)
		}
	}
}

// Metode bayar dari provider disimpan di event karena struk pelanggan membacanya dari sana.
func TestApplyPaymentStoresMethod(t *testing.T) {
	pool := testutil.NewDB(t)
	svc, _ := paySvc(pool)
	id, _, _ := pendingOrder(t, pool)
	ref, amount := payRef(t, pool, id)
	n := notif(ref, amount, payment.StatusPaid)
	n.Method, n.Raw = "BCA Virtual Account", []byte("bukan json")
	provider := scan[string](t, pool, `SELECT provider FROM payments WHERE order_id=$1`, id)
	if _, err := svc.ApplyPayment(ctx, provider, n); err != nil {
		t.Fatal(err)
	}
	if m := scan[string](t, pool, `SELECT data->>'method' FROM order_events WHERE order_id=$1 AND event_type='payment_paid'`, id); m != n.Method {
		t.Errorf("metode %q", m)
	}
}
