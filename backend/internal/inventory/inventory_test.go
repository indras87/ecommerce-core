package inventory_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/inventory"
	"ecommerce-core/backend/internal/testutil"
)

var ctx = context.Background()

// applyTx menjalankan satu Apply dalam transaksinya sendiri.
func applyTx(pool *pgxpool.Pool, c inventory.Change) (int32, error) {
	var stock int32
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) (err error) {
		stock, err = inventory.Apply(ctx, gen.New(tx), c)
		return
	})
	return stock, err
}

func countMovements(t *testing.T, pool *pgxpool.Pool, variantID int64) (n int) {
	t.Helper()
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM inventory_movements WHERE variant_id=$1`, variantID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func stockOf(t *testing.T, pool *pgxpool.Pool, variantID int64) (s int32) {
	t.Helper()
	if err := pool.QueryRow(ctx, `SELECT stock FROM product_variants WHERE id=$1`, variantID).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestApplyDecrementAndInsufficient(t *testing.T) {
	pool := testutil.NewDB(t)
	id := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})

	got, err := applyTx(pool, inventory.Change{VariantID: id, Delta: -3, Reason: inventory.ReasonAdjustment, AdminUserID: "a1", Note: "koreksi"})
	if err != nil || got != 2 {
		t.Fatalf("got %d, %v", got, err)
	}
	var delta, after int32
	var admin, note string
	if err := pool.QueryRow(ctx, `SELECT delta, stock_after, admin_user_id, note FROM inventory_movements WHERE variant_id=$1`, id).
		Scan(&delta, &after, &admin, &note); err != nil {
		t.Fatal(err)
	}
	if delta != -3 || after != 2 || admin != "a1" || note != "koreksi" {
		t.Fatalf("movement: %d %d %q %q", delta, after, admin, note)
	}

	if _, err := applyTx(pool, inventory.Change{VariantID: id, Delta: -3, Reason: inventory.ReasonAdjustment}); !errors.Is(err, inventory.ErrInsufficientStock) {
		t.Fatalf("harus ErrInsufficientStock: %v", err)
	}
	if s := stockOf(t, pool, id); s != 2 {
		t.Fatalf("stok harus tetap 2, got %d", s)
	}
	if n := countMovements(t, pool, id); n != 1 {
		t.Fatalf("movement harus tetap 1, got %d", n)
	}
}

func TestApplyErrors(t *testing.T) {
	pool := testutil.NewDB(t)
	id := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 1})
	if _, err := applyTx(pool, inventory.Change{VariantID: 99999, Delta: 1, Reason: inventory.ReasonAdjustment}); !errors.Is(err, inventory.ErrVariantNotFound) {
		t.Errorf("varian tidak ada: %v", err)
	}
	if _, err := applyTx(pool, inventory.Change{VariantID: id, Delta: 0, Reason: inventory.ReasonAdjustment}); !errors.Is(err, inventory.ErrZeroDelta) {
		t.Errorf("delta 0: %v", err)
	}
	if _, err := applyTx(pool, inventory.Change{VariantID: id, Delta: 1, Reason: "bukan-alasan"}); err == nil {
		t.Error("alasan tidak dikenal harus ditolak")
	}
	if s := stockOf(t, pool, id); s != 1 {
		t.Errorf("stok harus tetap 1, got %d", s)
	}
}

func TestApplyAllSortsByVariantID(t *testing.T) {
	pool := testutil.NewDB(t)
	v := []int64{
		testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5}),
		testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5}),
		testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5}),
	}
	changes := []inventory.Change{
		{VariantID: v[2], Delta: -1, Reason: inventory.ReasonOrderReserved},
		{VariantID: v[0], Delta: -1, Reason: inventory.ReasonOrderReserved},
		{VariantID: v[1], Delta: -1, Reason: inventory.ReasonOrderReserved},
	}
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) error { return inventory.ApplyAll(ctx, gen.New(tx), changes) })
	if err != nil {
		t.Fatal(err)
	}
	if changes[0].VariantID != v[2] {
		t.Error("ApplyAll tidak boleh mengubah urutan slice pemanggil")
	}
	rows, err := pool.Query(ctx, `SELECT variant_id FROM inventory_movements ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		got = append(got, id)
	}
	if !slices.Equal(got, v) {
		t.Fatalf("urutan movement %v, want %v", got, v)
	}
}

func TestApplyAllRollsBackOnError(t *testing.T) {
	pool := testutil.NewDB(t)
	a := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	b := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 0})
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) error {
		return inventory.ApplyAll(ctx, gen.New(tx), []inventory.Change{
			{VariantID: a, Delta: -1, Reason: inventory.ReasonOrderReserved},
			{VariantID: b, Delta: -1, Reason: inventory.ReasonOrderReserved},
		})
	})
	if !errors.Is(err, inventory.ErrInsufficientStock) {
		t.Fatalf("got %v", err)
	}
	if s := stockOf(t, pool, a); s != 5 {
		t.Errorf("stok a harus kembali 5, got %d", s)
	}
	if n := countMovements(t, pool, a); n != 0 {
		t.Errorf("movement a harus 0, got %d", n)
	}
}

func TestApplyConcurrentLastStock(t *testing.T) {
	pool := testutil.NewDB(t)
	id := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 1})
	const workers = 20
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, workers)
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = applyTx(pool, inventory.Change{VariantID: id, Delta: -1, Reason: inventory.ReasonOrderReserved})
		}()
	}
	close(start)
	wg.Wait()

	ok, insufficient := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, inventory.ErrInsufficientStock):
			insufficient++
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if ok != 1 || insufficient != workers-1 {
		t.Fatalf("sukses=%d insufficient=%d", ok, insufficient)
	}
	if s := stockOf(t, pool, id); s != 0 {
		t.Errorf("stok akhir %d", s)
	}
	if n := countMovements(t, pool, id); n != 1 {
		t.Errorf("movement %d", n)
	}
}
