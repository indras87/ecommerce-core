package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/testutil"
)

func countCategories(t *testing.T, ctx context.Context, pool interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM categories").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func insertCat(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, "INSERT INTO categories(name, slug) VALUES ('Kaos','kaos')")
	return err
}

func TestWithTxCommit(t *testing.T) {
	pool := testutil.NewDB(t)
	ctx := context.Background()
	if err := db.WithTx(ctx, pool, func(tx pgx.Tx) error { return insertCat(ctx, tx) }); err != nil {
		t.Fatal(err)
	}
	if n := countCategories(t, ctx, pool); n != 1 {
		t.Fatalf("want 1, got %d", n)
	}
}

func TestWithTxRollbackOnError(t *testing.T) {
	pool := testutil.NewDB(t)
	ctx := context.Background()
	boom := errors.New("boom")
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) error {
		if err := insertCat(ctx, tx); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("want boom, got %v", err)
	}
	if n := countCategories(t, ctx, pool); n != 0 {
		t.Fatalf("want 0, got %d", n)
	}
}

func TestWithTxRollbackOnPanic(t *testing.T) {
	pool := testutil.NewDB(t)
	ctx := context.Background()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("panic harus diteruskan")
			}
		}()
		_ = db.WithTx(ctx, pool, func(tx pgx.Tx) error {
			_ = insertCat(ctx, tx)
			panic("boom")
		})
	}()
	if n := countCategories(t, ctx, pool); n != 0 {
		t.Fatalf("want 0, got %d", n)
	}
}
