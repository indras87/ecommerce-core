# T07: Konfigurasi sqlc

**Fase:** 1 | **Bergantung pada:** T06 | **Perkiraan:** 30 menit

## Tujuan
Mengaktifkan sqlc dengan skema dari migrasi dan satu query awal, supaya task berikutnya cukup menambah file query.

## File
- Buat: `backend/sqlc.yaml`
- Buat: `backend/internal/db/queries/meta.sql`
- Ubah: `backend/go.mod`

## Langkah
1. Buat `backend/sqlc.yaml` (lihat Kode acuan). Skema diambil dari folder migrasi; sqlc membaca bagian `Up` file goose.
2. Buat `internal/db/queries/meta.sql` dengan query `-- name: Ping :one` → `SELECT 1::int AS ok;`.
3. Jalankan `make sqlc`; hasilnya ada di `internal/db/gen`. Commit file hasil generate (`gen/*.go`) karena dipakai build.
4. Tulis test kecil `internal/db/gen_test.go`: `gen.New(pool).Ping(ctx)` mengembalikan 1.

## Kode acuan
```yaml
version: "2"
sql:
  - engine: postgresql
    schema: internal/db/migrations
    queries: internal/db/queries
    gen:
      go:
        package: gen
        out: internal/db/gen
        sql_package: pgx/v5
        emit_empty_slices: true
        emit_pointers_for_null_types: false
```
Query dengan parameter opsional memakai `sqlc.narg('nama')`.

## Verifikasi
- `make sqlc` → sukses tanpa error
- `cd backend && go test -p 1 ./internal/db/...` → lulus termasuk `TestPing`

## Selesai jika
- [ ] `internal/db/gen` ter-generate dan ter-commit
- [ ] `go build ./...` sukses
- [ ] Commit: `feat(db): aktifkan sqlc`

## Jebakan umum
- Tipe `BIGINT` menjadi `int64`, `TIMESTAMPTZ` menjadi `pgtype.Timestamptz`, kolom nullable menjadi `pgtype.*`. Terima dan pakai tipe itu, jangan menambah konversi sendiri di setiap tempat.
- Jika sqlc mengeluh soal `-- +goose Down`, pastikan baris itu persis `-- +goose Down`.
