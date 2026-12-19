package voucher_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/testutil"
	"ecommerce-core/backend/internal/voucher"
)

var ctx = context.Background()

// claimOrder membuat order baru lalu menjalankan Claim + Record dalam satu transaksi.
func claimOrder(t *testing.T, pool *pgxpool.Pool, code, userID string) error {
	t.Helper()
	orderID := testutil.MakeOrderRow(t, pool, userID)
	return db.WithTx(ctx, pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		res, err := voucher.Claim(ctx, q, code, userID, time.Now(), 100000, 10000)
		if err != nil {
			return err
		}
		return voucher.Record(ctx, q, res, orderID, userID)
	})
}

func codeOf(err error) string {
	var ve *voucher.Error
	if errors.As(err, &ve) {
		return ve.Code
	}
	return "other:" + err.Error()
}

func activeCount(t *testing.T, pool *pgxpool.Pool) (n int) {
	t.Helper()
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestClaimUsageLimitConcurrent(t *testing.T) {
	pool := testutil.NewDB(t)
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "RAME", UsageLimit: 3})
	const workers = 15
	// Order dibuat dulu di luar goroutine agar t.Fatal tidak dipanggil dari goroutine lain.
	orders := make([]int64, workers)
	for i := range orders {
		orders[i] = testutil.MakeOrderRow(t, pool, "u"+string(rune('a'+i)))
	}
	errs := make([]error, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			userID := "u" + string(rune('a'+i))
			errs[i] = db.WithTx(ctx, pool, func(tx pgx.Tx) error {
				q := gen.New(tx)
				res, err := voucher.Claim(ctx, q, "rame", userID, time.Now(), 100000, 10000)
				if err != nil {
					return err
				}
				return voucher.Record(ctx, q, res, orders[i], userID)
			})
		}()
	}
	close(start)
	wg.Wait()
	ok, full := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case codeOf(err) == "voucher_usage_limit":
			full++
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if ok != 3 || full != workers-3 {
		t.Fatalf("sukses %d, kuota habis %d; want 3 dan %d", ok, full, workers-3)
	}
	if n := activeCount(t, pool); n != 3 {
		t.Fatalf("redemption aktif %d, want 3", n)
	}
}

func TestClaimPerUserLimit(t *testing.T) {
	pool := testutil.NewDB(t)
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "SEKALI", PerUserLimit: 1})
	if err := claimOrder(t, pool, "SEKALI", "u1"); err != nil {
		t.Fatalf("klaim pertama: %v", err)
	}
	if err := claimOrder(t, pool, "SEKALI", "u1"); codeOf(err) != "voucher_user_limit" {
		t.Fatalf("klaim kedua user sama: %v", err)
	}
	if err := claimOrder(t, pool, "SEKALI", "u2"); err != nil {
		t.Fatalf("user lain: %v", err)
	}
}

func TestClaimNotFoundAndNormalizesCode(t *testing.T) {
	pool := testutil.NewDB(t)
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "HEMAT10"})
	if err := claimOrder(t, pool, "TIDAKADA", "u1"); codeOf(err) != "voucher_not_found" {
		t.Fatalf("tidak ada: %v", err)
	}
	if err := claimOrder(t, pool, "  hemat10 ", "u1"); err != nil {
		t.Fatalf("kode huruf kecil dengan spasi: %v", err)
	}
}

func TestClaimComputesAndRecordsDiscount(t *testing.T) {
	pool := testutil.NewDB(t)
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "ONGKIR", Type: "free_shipping"})
	orderID := testutil.MakeOrderRow(t, pool, "u1")
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		res, err := voucher.Claim(ctx, q, "ONGKIR", "u1", time.Now(), 100000, 10000)
		if err != nil {
			return err
		}
		if res.ItemDiscount != 0 || res.ShippingDiscount != 10000 {
			t.Errorf("diskon: %+v", res)
		}
		return voucher.Record(ctx, q, res, orderID, "u1")
	})
	if err != nil {
		t.Fatal(err)
	}
	var amount int64
	if err := pool.QueryRow(ctx, `SELECT discount_amount FROM voucher_redemptions WHERE order_id = $1`, orderID).Scan(&amount); err != nil || amount != 10000 {
		t.Fatalf("discount_amount %d %v", amount, err)
	}
}

func TestPreviewDoesNotConsumeQuota(t *testing.T) {
	pool := testutil.NewDB(t)
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "PREV", UsageLimit: 1})
	res, err := voucher.Preview(ctx, gen.New(pool), "prev", "u1", time.Now(), 200000, 0)
	if err != nil || res.ItemDiscount != 20000 {
		t.Fatalf("preview: %+v %v", res, err)
	}
	if n := activeCount(t, pool); n != 0 {
		t.Fatalf("preview tidak boleh mencatat redemption: %d", n)
	}
	if _, err := voucher.Preview(ctx, gen.New(pool), "NOPE", "u1", time.Now(), 1, 0); codeOf(err) != "voucher_not_found" {
		t.Fatalf("tidak ada: %v", err)
	}
}

func TestReleaseRestoresQuota(t *testing.T) {
	pool := testutil.NewDB(t)
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "SATU", UsageLimit: 1})
	orderID := testutil.MakeOrderRow(t, pool, "u1")
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		res, err := voucher.Claim(ctx, q, "SATU", "u1", time.Now(), 100000, 10000)
		if err != nil {
			return err
		}
		return voucher.Record(ctx, q, res, orderID, "u1")
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := claimOrder(t, pool, "SATU", "u2"); codeOf(err) != "voucher_usage_limit" {
		t.Fatalf("sebelum release: %v", err)
	}
	if released, err := voucher.Release(ctx, gen.New(pool), orderID); err != nil || !released {
		t.Fatalf("release: %v %v", released, err)
	}
	if err := claimOrder(t, pool, "SATU", "u2"); err != nil {
		t.Fatalf("setelah release: %v", err)
	}
}

func TestReleaseIdempotent(t *testing.T) {
	pool := testutil.NewDB(t)
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "ULANG"})
	orderID := testutil.MakeOrderRow(t, pool, "u1")
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		res, err := voucher.Claim(ctx, q, "ULANG", "u1", time.Now(), 100000, 10000)
		if err != nil {
			return err
		}
		return voucher.Record(ctx, q, res, orderID, "u1")
	})
	if err != nil {
		t.Fatal(err)
	}
	q := gen.New(pool)
	if r, err := voucher.Release(ctx, q, orderID); err != nil || !r {
		t.Fatalf("release pertama: %v %v", r, err)
	}
	if r, err := voucher.Release(ctx, q, orderID); err != nil || r {
		t.Fatalf("release kedua harus false: %v %v", r, err)
	}
	if r, err := voucher.Release(ctx, q, testutil.MakeOrderRow(t, pool, "u1")); err != nil || r {
		t.Fatalf("order tanpa voucher harus false: %v %v", r, err)
	}
}
