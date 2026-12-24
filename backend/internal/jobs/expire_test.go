package jobs_test

import (
	"context"
	"fmt"
	"maps"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/jobs"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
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

// Order buatan factory kedaluwarsa 30 menit dari sekarang; Clock job disuntik 1 jam ke depan,
// jadi semua order factory dianggap kedaluwarsa kecuali expires_at-nya digeser.
func setup(t *testing.T) (*pgxpool.Pool, *order.Service, *jobs.Expirer) {
	t.Helper()
	pool := testutil.NewDB(t)
	svc := order.NewService(pool, nil, 30*time.Minute)
	clock := func() time.Time { return time.Now().Add(time.Hour) }
	return pool, svc, &jobs.Expirer{Pool: pool, Orders: svc, Clock: clock}
}

func newOrder(t *testing.T, pool *pgxpool.Pool, stock int32, qty int32, voucher string) (orderID, variantID int64) {
	t.Helper()
	variantID = testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: stock})
	if voucher != "" {
		testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: voucher, UsageLimit: 1})
	}
	orderID = testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{Items: []testutil.ItemOpts{{VariantID: variantID, Quantity: qty}}, VoucherCode: voucher})
	return
}

func stock(t *testing.T, pool *pgxpool.Pool, v int64) int32 {
	return scan[int32](t, pool, `SELECT stock FROM product_variants WHERE id=$1`, v)
}

func TestExpireCancelsOnlyExpiredPending(t *testing.T) {
	pool, _, ex := setup(t)
	expired, v1 := newOrder(t, pool, 10, 3, "EXP1")
	fresh, v2 := newOrder(t, pool, 10, 2, "")
	paid, v3 := newOrder(t, pool, 10, 1, "")
	if _, err := pool.Exec(ctx, `UPDATE payments SET expires_at = now() + interval '3 hours' WHERE order_id=$1`, fresh); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE orders SET status='paid' WHERE id=$1`, paid); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE payments SET status='paid' WHERE order_id=$1`, paid); err != nil {
		t.Fatal(err)
	}

	n, err := ex.RunOnce(ctx)
	if err != nil || n != 1 {
		t.Fatalf("RunOnce: %d %v", n, err)
	}
	status := func(id int64) string { return scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, id) }
	if status(expired) != "cancelled" || status(fresh) != "pending_payment" || status(paid) != "paid" {
		t.Errorf("status: %s %s %s", status(expired), status(fresh), status(paid))
	}
	if scan[string](t, pool, `SELECT status FROM payments WHERE order_id=$1`, expired) != "expired" {
		t.Error("payment harus expired")
	}
	if stock(t, pool, v1) != 10 || stock(t, pool, v2) != 8 || stock(t, pool, v3) != 9 {
		t.Errorf("stok %d %d %d", stock(t, pool, v1), stock(t, pool, v2), stock(t, pool, v3))
	}
	if scan[int](t, pool, `SELECT count(*) FROM voucher_redemptions WHERE order_id=$1 AND released_at IS NOT NULL`, expired) != 1 {
		t.Error("voucher harus dilepas")
	}
	if n, err := ex.RunOnce(ctx); err != nil || n != 0 {
		t.Errorf("run kedua: %d %v", n, err)
	}
	if stock(t, pool, v1) != 10 {
		t.Error("stok bertambah dua kali")
	}
}

// Lebih dari satu batch (50) harus habis dalam satu RunOnce.
func TestExpireDrainsMoreThanOneBatch(t *testing.T) {
	pool, _, ex := setup(t)
	const total = 53
	for range total {
		newOrder(t, pool, 5, 1, "")
	}
	if n, err := ex.RunOnce(ctx); err != nil || n != total {
		t.Fatalf("RunOnce: %d %v", n, err)
	}
	if left := scan[int](t, pool, `SELECT count(*) FROM orders WHERE status='pending_payment'`); left != 0 {
		t.Errorf("sisa pending %d", left)
	}
}

// Dua runner paralel: tiap order dibatalkan tepat sekali dan stok kembali sekali.
// Uji mutasi: hapus "FOR UPDATE" dari GetOrderForUpdate (orders.sql, make sqlc); test ini harus gagal. Sudah dicoba.
func TestExpireTwoRunnersNoDouble(t *testing.T) {
	pool, _, ex := setup(t)
	const orders = 12
	var variants []int64
	for i := range orders {
		_, v := newOrder(t, pool, 10, 4, fmt.Sprintf("TWO%d", i))
		variants = append(variants, v)
	}
	counts := make([]int, 2)
	errs := make([]error, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			counts[i], errs[i] = ex.RunOnce(ctx)
		}()
	}
	close(start)
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatal(errs)
	}
	if counts[0]+counts[1] != orders {
		t.Fatalf("total dibatalkan %d, harus %d", counts[0]+counts[1], orders)
	}
	for _, v := range variants {
		if stock(t, pool, v) != 10 {
			t.Fatalf("stok varian %d = %d, harus 10", v, stock(t, pool, v))
		}
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM inventory_movements WHERE reason='order_released'`); n != orders {
		t.Errorf("movement order_released %d", n)
	}
}

// Job dan webhook failed untuk order yang sama: stok kembali tepat sekali.
// Uji mutasi: hapus "FOR UPDATE" dari GetOrderForUpdate (orders.sql, make sqlc); test ini harus gagal. Sudah dicoba.
func TestExpireVsWebhookRace(t *testing.T) {
	pool, svc, ex := setup(t)
	for r := 0; r < 20; r++ {
		orderID, v := newOrder(t, pool, 10, 4, fmt.Sprintf("RACE%d", r))
		ref := scan[string](t, pool, `SELECT reference FROM payments WHERE order_id=$1`, orderID)
		amount := scan[int64](t, pool, `SELECT amount FROM payments WHERE order_id=$1`, orderID)
		n := payment.Notification{Kind: payment.KindPayment, Reference: ref, Status: "failed", Amount: amount, Raw: []byte(`{}`)}

		start := make(chan struct{})
		var wg sync.WaitGroup
		for range 2 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if _, err := ex.RunOnce(ctx); err != nil {
					t.Error(err)
				}
			}()
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if _, err := svc.ApplyPayment(ctx, "dummy", n); err != nil {
					t.Error(err)
				}
			}()
		}
		close(start)
		wg.Wait()
		if stock(t, pool, v) != 10 || scan[int](t, pool, `SELECT count(*) FROM inventory_movements WHERE order_id=$1 AND reason='order_released'`, orderID) != 1 ||
			scan[int](t, pool, `SELECT count(*) FROM voucher_redemptions WHERE order_id=$1 AND released_at IS NOT NULL`, orderID) != 1 ||
			scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID) != "cancelled" {
			t.Fatalf("putaran %d: stok %d", r, stock(t, pool, v))
		}
	}
}

// Job kedaluwarsa dan webhook paid bersamaan: tidak deadlock dan hasil akhir konsisten.
func TestExpireVsPaidWebhookRace(t *testing.T) {
	pool, svc, ex := setup(t)
	for r := 0; r < 20; r++ {
		orderID, v := newOrder(t, pool, 10, 4, fmt.Sprintf("PAID%d", r))
		ref := scan[string](t, pool, `SELECT reference FROM payments WHERE order_id=$1`, orderID)
		amount := scan[int64](t, pool, `SELECT amount FROM payments WHERE order_id=$1`, orderID)
		n := payment.Notification{Kind: payment.KindPayment, Reference: ref, Status: "paid", Amount: amount, Raw: []byte(`{}`)}

		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); <-start; _, err := ex.RunOnce(ctx); check(t, err) }()
		go func() { defer wg.Done(); <-start; _, err := svc.ApplyPayment(ctx, "dummy", n); check(t, err) }()
		close(start)
		wg.Wait()

		switch s := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID); s {
		case "paid":
			if stock(t, pool, v) != 6 {
				t.Fatalf("putaran %d paid: stok %d", r, stock(t, pool, v))
			}
		case "cancelled":
			if stock(t, pool, v) != 10 || scan[int](t, pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='payment_after_cancel'`, orderID) > 1 {
				t.Fatalf("putaran %d cancelled: stok %d", r, stock(t, pool, v))
			}
		default:
			t.Fatalf("status %q", s)
		}
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Error(err)
	}
}

func TestStartStopsOnCancelAndRuns(t *testing.T) {
	pool, _, ex := setup(t)
	orderID, v := newOrder(t, pool, 10, 2, "")
	c, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { ex.Start(c, 10*time.Millisecond); close(done) }()

	deadline := time.Now().Add(5 * time.Second)
	for scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID) != "cancelled" {
		if time.Now().After(deadline) {
			t.Fatal("job tidak membatalkan order")
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Start tidak berhenti setelah ctx batal")
	}
	if stock(t, pool, v) != 10 {
		t.Errorf("stok %d", stock(t, pool, v))
	}
}

// Database gagal di titik mana pun: order yang belum selesai diproses tetap utuh dan putaran berikutnya menyelesaikannya.
func TestExpireEveryQueryFails(t *testing.T) {
	pool, _, exp := setup(t)
	id, v := newOrder(t, pool, 10, 2, "")
	if _, err := pool.Exec(context.Background(), `UPDATE payments SET expires_at = '2000-01-01' WHERE order_id=$1`, id); err != nil {
		t.Fatal(err)
	}
	before := testutil.Snapshot(t, pool)
	var err error
	testutil.EveryQueryFails(t, pool, func() { _, err = exp.RunOnce(context.Background()) }, func(n int) {
		if err == nil {
			t.Errorf("query ke-%d gagal tetapi job melapor sukses", n)
		}
		if !maps.Equal(before, testutil.Snapshot(t, pool)) {
			t.Fatalf("query ke-%d gagal tetapi database berubah", n)
		}
	})
	if err != nil || stock(t, pool, v) != 10 {
		t.Fatalf("setelah pulih: %v stok=%d", err, stock(t, pool, v))
	}
}
