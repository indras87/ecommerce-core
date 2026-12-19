package inventory_test

import (
	"errors"
	"sync"
	"testing"

	"ecommerce-core/backend/internal/inventory"
	"ecommerce-core/backend/internal/testutil"
)

func TestAdjustAddAndRemove(t *testing.T) {
	pool := testutil.NewDB(t)
	id := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	if s, err := inventory.Adjust(ctx, pool, id, 10, "stok masuk", "a1"); err != nil || s != 15 {
		t.Fatalf("tambah: %d %v", s, err)
	}
	if s, err := inventory.Adjust(ctx, pool, id, -3, "rusak", "a1"); err != nil || s != 12 {
		t.Fatalf("kurang: %d %v", s, err)
	}
	if _, err := inventory.Adjust(ctx, pool, id, -13, "kebanyakan", "a1"); !errors.Is(err, inventory.ErrInsufficientStock) {
		t.Fatalf("melebihi stok: %v", err)
	}
	if s := stockOf(t, pool, id); s != 12 {
		t.Fatalf("stok harus tetap 12, got %d", s)
	}
	var adminID, note string
	if err := pool.QueryRow(ctx, `SELECT admin_user_id, note FROM inventory_movements WHERE variant_id=$1 ORDER BY id DESC LIMIT 1`, id).Scan(&adminID, &note); err != nil {
		t.Fatal(err)
	}
	if adminID != "a1" || note != "rusak" {
		t.Fatalf("movement: %q %q", adminID, note)
	}
}

func TestAdjustValidation(t *testing.T) {
	pool := testutil.NewDB(t)
	id := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	cases := map[string]struct {
		delta int
		note  string
		want  error
	}{
		"delta nol":           {0, "catatan valid", inventory.ErrZeroDelta},
		"delta terlalu besar": {100001, "catatan valid", inventory.ErrDeltaOutOfRange},
		"delta terlalu kecil": {-100001, "catatan valid", inventory.ErrDeltaOutOfRange},
		"catatan pendek":      {1, "ab", inventory.ErrNoteLength},
		"catatan kosong":      {1, "   ", inventory.ErrNoteLength},
	}
	for name, c := range cases {
		if _, err := inventory.Adjust(ctx, pool, id, c.delta, c.note, "a1"); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := inventory.Adjust(ctx, pool, 99999, 1, "varian tidak ada", "a1"); !errors.Is(err, inventory.ErrVariantNotFound) {
		t.Errorf("varian tidak ada: %v", err)
	}
	if s := stockOf(t, pool, id); s != 5 || countMovements(t, pool, id) != 0 {
		t.Errorf("validasi tidak boleh mengubah stok: %d", s)
	}
}

func TestAdjustConcurrent(t *testing.T) {
	pool := testutil.NewDB(t)
	id := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 1})
	const workers = 10
	var wg sync.WaitGroup
	errs := make([]error, workers)
	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = inventory.Adjust(ctx, pool, id, -1, "koreksi bersamaan", "a1")
		}()
	}
	close(start)
	wg.Wait()
	ok := 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, inventory.ErrInsufficientStock):
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if ok != 1 {
		t.Fatalf("sukses %d, want 1", ok)
	}
	if s := stockOf(t, pool, id); s != 0 {
		t.Fatalf("stok akhir %d", s)
	}
}
