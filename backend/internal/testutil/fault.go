package testutil

import (
	"context"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// fault membatalkan satu query ke-n lewat tracer pgx. Setiap query, termasuk begin dan commit, melewati tracer.
type fault struct {
	mu   sync.Mutex
	left int // 0 = tidak aktif
}

func (f *fault) TraceQueryStart(ctx context.Context, _ *pgx.Conn, q pgx.TraceQueryStartData) context.Context {
	f.mu.Lock()
	defer f.mu.Unlock()
	// Rollback tidak dihitung: gagal atau tidak, transaksi tetap dibuang.
	if f.left > 0 && q.SQL != "rollback" {
		f.left--
		if f.left == 0 {
			c, cancel := context.WithCancel(ctx)
			cancel()
			return c
		}
	}
	return ctx
}

func (f *fault) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// EveryQueryFails memanggil step berulang kali: pada putaran ke-n, query ke-n yang dijalankan step gagal.
// failed dipanggil setelah tiap putaran yang mengalami kegagalan. Bila tidak ada lagi query yang bisa
// digagalkan, putaran terakhir berjalan normal dan fungsi selesai. Hasilnya: setiap titik gagal database
// pada step pernah dicoba. pool harus dari NewDB.
func EveryQueryFails(t *testing.T, pool *pgxpool.Pool, step func(), failed func(n int)) {
	t.Helper()
	f := pool.Config().ConnConfig.Tracer.(*fault)
	set := func(n int) (left int) {
		f.mu.Lock()
		defer f.mu.Unlock()
		left, f.left = f.left, n
		return left
	}
	for n := 1; ; n++ {
		if n > 200 {
			t.Fatal("lebih dari 200 query dalam satu operasi")
		}
		set(n)
		step()
		if set(0) > 0 {
			if n == 1 {
				t.Fatal("operasi tidak menjalankan query apa pun")
			}
			return
		}
		failed(n)
	}
}

// Snapshot mengembalikan isi semua tabel per nama tabel, untuk membandingkan keadaan sebelum dan sesudah operasi.
func Snapshot(t *testing.T, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	out := map[string]string{}
	rows, err := pool.Query(context.Background(), "SELECT tablename FROM pg_tables WHERE schemaname='public' AND tablename <> 'goose_db_version'")
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		var v string
		id := pgx.Identifier{n}.Sanitize()
		if err := pool.QueryRow(context.Background(), "SELECT coalesce(string_agg(to_jsonb(t)::text, E'\\n' ORDER BY to_jsonb(t)::text), '') FROM "+id+" t").Scan(&v); err != nil {
			t.Fatal(err)
		}
		out[n] = v
	}
	return out
}
