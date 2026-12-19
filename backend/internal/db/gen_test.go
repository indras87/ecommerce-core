package db_test

import (
	"context"
	"testing"

	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/testutil"
)

func TestPing(t *testing.T) {
	pool := testutil.NewDB(t)
	got, err := gen.New(pool).Ping(context.Background())
	if err != nil || got != 1 {
		t.Fatalf("got %d, err %v", got, err)
	}
}
