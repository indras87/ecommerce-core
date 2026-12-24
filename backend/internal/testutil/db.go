// Package testutil berisi helper untuk test yang memakai PostgreSQL asli.
package testutil

import (
	"context"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db"
)

const defaultTestURL = "postgres://ecommerce:ecommerce@localhost:5442/ecommerce_test?sslmode=disable"

var once sync.Once

// NewDB mengembalikan pool ke database test dengan semua tabel kosong.
// Hanya memakai TEST_DATABASE_URL; nama database wajib berakhiran _test.
func NewDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = defaultTestURL
	}
	u, err := url.Parse(dsn)
	if err != nil || !strings.HasSuffix(strings.TrimPrefix(u.Path, "/"), "_test") {
		t.Fatalf("TEST_DATABASE_URL harus menunjuk database berakhiran _test: %q", dsn)
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Tracer = &fault{} // dipakai EveryQueryFails; tanpa itu tidak berpengaruh
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("koneksi database test: %v", err)
	}
	t.Cleanup(pool.Close)

	once.Do(func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"); err != nil {
			t.Fatalf("reset skema: %v", err)
		}
		if err := db.Migrate(ctx, dsn); err != nil {
			t.Fatalf("migrasi: %v", err)
		}
	})

	rows, err := pool.Query(ctx, "SELECT tablename FROM pg_tables WHERE schemaname='public' AND tablename <> 'goose_db_version'")
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, `"`+n+`"`)
	}
	rows.Close()
	if len(tables) > 0 {
		if _, err := pool.Exec(ctx, "TRUNCATE "+strings.Join(tables, ",")+" RESTART IDENTITY CASCADE"); err != nil {
			t.Fatalf("truncate: %v", err)
		}
	}
	return pool
}
