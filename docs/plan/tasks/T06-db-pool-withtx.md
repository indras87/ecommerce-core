# T06: Pool pgx, helper WithTx dan helper test database

**Fase:** 1 | **Bergantung pada:** T05 | **Perkiraan:** 60 menit

## Tujuan
Membuat pool koneksi, helper `WithTx` untuk semua operasi uang dan stok, dan paket `internal/testutil` untuk test dengan PostgreSQL asli.

## File
- Buat: `backend/internal/db/pool.go`
- Buat: `backend/internal/db/tx.go`
- Buat: `backend/internal/db/tx_test.go`
- Buat: `backend/internal/testutil/db.go`
- Ubah: -

## Langkah
1. `internal/db/pool.go`: `func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error)` memakai `pgxpool.New`, lalu `Ping`.
2. `internal/db/tx.go`: `WithTx` (lihat Kode acuan). `defer tx.Rollback(ctx)` aman dipanggil setelah commit. Jika `fn` mengembalikan error → rollback dan kembalikan error itu apa adanya.
3. `internal/testutil/db.go`: `func NewDB(t *testing.T) *pgxpool.Pool`. Baca `TEST_DATABASE_URL` (default `postgres://ecommerce:ecommerce@localhost:5432/ecommerce_test?sslmode=disable`). Sekali per proses test (`sync.Once`): `DROP SCHEMA public CASCADE; CREATE SCHEMA public;` lalu `db.Migrate`. Di setiap pemanggilan: `TRUNCATE` semua tabel (ambil nama tabel dari `pg_tables` skema `public` kecuali `goose_db_version`) dengan `RESTART IDENTITY CASCADE`. Daftarkan `t.Cleanup(pool.Close)`.
4. Tulis `tx_test.go`: (1) `fn` sukses → perubahan tersimpan; (2) `fn` return error → perubahan di-rollback; (3) `fn` panic → rollback lalu panic diteruskan. Gunakan tabel `categories` untuk uji.
5. Pastikan test lain TIDAK memakai `t.Parallel()` pada test yang menyentuh database.

## Kode acuan
```go
// WithTx menjalankan fn dalam satu transaksi. Commit jika fn sukses, rollback jika error atau panic.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) (err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()
	if err = fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}
```
Setelah sqlc aktif (T07), pemakaian: `q := gen.New(tx)` di dalam `fn`.

## Verifikasi
- `cd backend && go test -p 1 ./internal/db/...` → lulus (`make up` harus sudah jalan)
- Test `TestWithTxCommit`, `TestWithTxRollbackOnError`, `TestWithTxRollbackOnPanic` ada

## Selesai jika
- [ ] Semua operasi uang/stok nanti memakai `db.WithTx`
- [ ] `testutil.NewDB` mengosongkan data antar test
- [ ] Commit: `feat(db): tambah pool, WithTx dan helper test database`

## Jebakan umum
- `go test ./...` tanpa `-p 1` membuat package saling menghapus data. Selalu pakai `make test`.
- Jangan menjalankan `DROP SCHEMA` terhadap `DATABASE_URL`; test hanya boleh memakai `TEST_DATABASE_URL`. Tambahkan guard: tolak jika nama database tidak berakhiran `_test`.
