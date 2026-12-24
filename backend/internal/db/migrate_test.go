package db_test

import (
	"context"
	"testing"

	"ecommerce-core/backend/internal/db"
)

func TestConnectionErrors(t *testing.T) {
	ctx := context.Background()
	for name, dsn := range map[string]string{
		"alamat rusak":       "postgres://%zz",
		"server tidak hidup": "postgres://u:p@127.0.0.1:1/x_test?sslmode=disable&connect_timeout=1",
	} {
		if pool, err := db.NewPool(ctx, dsn); err == nil {
			pool.Close()
			t.Errorf("NewPool, %s: harus error", name)
		}
		if err := db.Migrate(ctx, dsn); err == nil {
			t.Errorf("Migrate, %s: harus error", name)
		}
	}
}
