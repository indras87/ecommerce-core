package order_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/order"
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

func stockOf(t *testing.T, pool *pgxpool.Pool, variantID int64) int32 {
	return scan[int32](t, pool, `SELECT stock FROM product_variants WHERE id=$1`, variantID)
}

func newSvc(pool *pgxpool.Pool) *order.Service { return order.NewService(pool, nil, 0) }

// pendingOrder membuat order pending dengan dua varian (stok awal 10, dipesan 3 dan 2) dan voucher.
func pendingOrder(t *testing.T, pool *pgxpool.Pool) (orderID, v1, v2 int64) {
	t.Helper()
	v1 = testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 10})
	v2 = testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 10})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "HEMAT10", UsageLimit: 1})
	orderID = testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{
		Items:       []testutil.ItemOpts{{VariantID: v2, Quantity: 2}, {VariantID: v1, Quantity: 3}},
		VoucherCode: "HEMAT10",
	})
	if stockOf(t, pool, v1) != 7 || stockOf(t, pool, v2) != 8 {
		t.Fatal("factory harus mengurangi stok seperti checkout")
	}
	return orderID, v1, v2
}

func TestCancelUnpaidRestoresStockAndVoucher(t *testing.T) {
	pool := testutil.NewDB(t)
	orderID, v1, v2 := pendingOrder(t, pool)

	ok, err := newSvc(pool).CancelUnpaid(ctx, orderID, "expired", "kedaluwarsa")
	if err != nil || !ok {
		t.Fatalf("cancel: %v %v", ok, err)
	}
	if got := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID); got != "cancelled" {
		t.Errorf("status order %q", got)
	}
	if got := scan[string](t, pool, `SELECT status FROM payments WHERE order_id=$1`, orderID); got != "expired" {
		t.Errorf("status payment %q", got)
	}
	if stockOf(t, pool, v1) != 10 || stockOf(t, pool, v2) != 10 {
		t.Errorf("stok: %d %d", stockOf(t, pool, v1), stockOf(t, pool, v2))
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM inventory_movements WHERE order_id=$1 AND reason='order_released' AND delta > 0`, orderID); n != 2 {
		t.Errorf("movement order_released: %d", n)
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM voucher_redemptions WHERE order_id=$1 AND released_at IS NOT NULL`, orderID); n != 1 {
		t.Errorf("redemption dilepas: %d", n)
	}
	if reason := scan[string](t, pool, `SELECT data->>'reason' FROM order_events WHERE order_id=$1 AND event_type='order_cancelled'`, orderID); reason != "kedaluwarsa" {
		t.Errorf("event order_cancelled reason %q", reason)
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='stock_restocked'`, orderID); n != 1 {
		t.Errorf("event stok: %d", n)
	}
	// kuota voucher kembali
	if n := scan[int](t, pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NULL`); n != 0 {
		t.Errorf("redemption aktif: %d", n)
	}
}

func TestCancelIdempotent(t *testing.T) {
	pool := testutil.NewDB(t)
	orderID, v1, v2 := pendingOrder(t, pool)
	svc := newSvc(pool)
	if ok, err := svc.CancelUnpaid(ctx, orderID, "failed", "gagal"); err != nil || !ok {
		t.Fatalf("pertama: %v %v", ok, err)
	}
	if ok, err := svc.CancelUnpaid(ctx, orderID, "failed", "gagal"); err != nil || ok {
		t.Fatalf("kedua harus false: %v %v", ok, err)
	}
	if stockOf(t, pool, v1) != 10 || stockOf(t, pool, v2) != 10 {
		t.Fatalf("stok bertambah dua kali: %d %d", stockOf(t, pool, v1), stockOf(t, pool, v2))
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='order_cancelled'`, orderID); n != 1 {
		t.Fatalf("event order_cancelled %d", n)
	}
	if got := scan[string](t, pool, `SELECT status FROM payments WHERE order_id=$1`, orderID); got != "failed" {
		t.Fatalf("status payment %q", got)
	}
}

func TestCancelConcurrentOnce(t *testing.T) {
	pool := testutil.NewDB(t)
	orderID, v1, v2 := pendingOrder(t, pool)
	svc := newSvc(pool)
	const workers = 10
	results := make([]bool, workers)
	errs := make([]error, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i], errs[i] = svc.CancelUnpaid(ctx, orderID, "expired", "bersamaan")
		}()
	}
	close(start)
	wg.Wait()
	trues := 0
	for i := range workers {
		if errs[i] != nil {
			t.Errorf("worker %d: %v", i, errs[i])
		}
		if results[i] {
			trues++
		}
	}
	if trues != 1 {
		t.Fatalf("true %d kali, want 1", trues)
	}
	if stockOf(t, pool, v1) != 10 || stockOf(t, pool, v2) != 10 {
		t.Fatalf("stok kembali tepat sekali: %d %d", stockOf(t, pool, v1), stockOf(t, pool, v2))
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM inventory_movements WHERE reason='order_released'`); n != 2 {
		t.Fatalf("movement order_released %d, want 2", n)
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NOT NULL`); n != 1 {
		t.Fatalf("redemption dilepas %d", n)
	}
}

func TestCancelSkipsPaid(t *testing.T) {
	pool := testutil.NewDB(t)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "HEMAT10"})
	orderID := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{
		Status: "paid", Items: []testutil.ItemOpts{{VariantID: v, Quantity: 2}}, VoucherCode: "HEMAT10",
	})
	if ok, err := newSvc(pool).CancelUnpaid(ctx, orderID, "failed", "x"); err != nil || ok {
		t.Fatalf("order paid: %v %v", ok, err)
	}
	if stockOf(t, pool, v) != 3 {
		t.Errorf("stok berubah: %d", stockOf(t, pool, v))
	}
	if got := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID); got != "paid" {
		t.Errorf("status %q", got)
	}
	if got := scan[string](t, pool, `SELECT status FROM payments WHERE order_id=$1`, orderID); got != "paid" {
		t.Errorf("payment %q", got)
	}
	if n := scan[int](t, pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NULL`); n != 1 {
		t.Errorf("voucher tidak boleh dilepas: %d", n)
	}
}

func TestCancelWithDeletedVariant(t *testing.T) {
	pool := testutil.NewDB(t)
	gone := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	kept := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	orderID := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{
		Items: []testutil.ItemOpts{{VariantID: gone, Quantity: 1}, {VariantID: kept, Quantity: 2}},
	})
	if _, err := pool.Exec(ctx, `DELETE FROM product_variants WHERE id=$1`, gone); err != nil {
		t.Fatal(err)
	}
	if ok, err := newSvc(pool).CancelUnpaid(ctx, orderID, "expired", "x"); err != nil || !ok {
		t.Fatalf("cancel: %v %v", ok, err)
	}
	if stockOf(t, pool, kept) != 5 {
		t.Errorf("stok varian lain: %d", stockOf(t, pool, kept))
	}
}

func TestCancelErrors(t *testing.T) {
	pool := testutil.NewDB(t)
	svc := newSvc(pool)
	if _, err := svc.CancelUnpaid(ctx, 9999, "expired", "x"); !errors.Is(err, order.ErrOrderNotFound) {
		t.Errorf("order tak ada: %v", err)
	}
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	orderID := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{Items: []testutil.ItemOpts{{VariantID: v, Quantity: 1}}})
	if _, err := svc.CancelUnpaid(ctx, orderID, "paid", "x"); err == nil {
		t.Error("status pembayaran tidak valid harus ditolak")
	}
	if got := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, orderID); got != "pending_payment" {
		t.Errorf("order berubah: %q", got)
	}
}

func TestNewServiceDefaultsClock(t *testing.T) {
	if s := order.NewService(nil, nil, 0); s.Clock == nil {
		t.Fatal("clock nil harus jadi time.Now")
	}
}
