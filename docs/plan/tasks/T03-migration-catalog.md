# T03: Migrasi katalog dan stok

**Fase:** 1 | **Bergantung pada:** T02 | **Perkiraan:** 60 menit

## Tujuan
Menulis migrasi goose pertama untuk `categories`, `products`, `product_variants`, `inventory_movements`, serta fungsi `db.Migrate` yang menjalankan migrasi embed.

## File
- Buat: `backend/internal/db/migrations/00001_catalog.sql`
- Buat: `backend/internal/db/migrate.go`
- Buat: `backend/internal/db/embed.go`
- Ubah: `backend/go.mod`

## Langkah
1. Salin DDL tabel `categories`, `products`, `product_variants`, `inventory_movements` dari PLAN.md bagian 5 persis ke `00001_catalog.sql`, di bawah `-- +goose Up`, lalu tulis `-- +goose Down` yang `DROP TABLE` dalam urutan terbalik.
2. Buat `internal/db/embed.go`: `//go:embed migrations/*.sql` ke `var migrationsFS embed.FS`.
3. Buat `internal/db/migrate.go`: fungsi `Migrate(ctx context.Context, databaseURL string) error` yang membuka koneksi `database/sql` memakai driver `pgx` (`github.com/jackc/pgx/v5/stdlib`), `goose.SetBaseFS(migrationsFS)`, `goose.SetDialect("postgres")`, lalu `goose.UpContext(ctx, db, "migrations")`.
4. Tambahkan dependensi: `go get github.com/pressly/goose/v3 github.com/jackc/pgx/v5`.
5. Di `cmd/api/main.go` belum perlu perubahan; subcommand `migrate` ditambahkan di T11. Verifikasi migrasi sementara lewat CLI goose.

## Kode acuan
Perintah goose CLI untuk verifikasi:
```sh
cd backend
export GOOSE_DRIVER=postgres GOOSE_DBSTRING='postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable' GOOSE_MIGRATION_DIR=internal/db/migrations
go tool goose up && go tool goose down && go tool goose up
```

## Verifikasi
- Perintah goose di atas → `up`, `down`, `up` sukses tanpa error
- `docker compose exec postgres psql -U ecommerce -d ecommerce -c '\d product_variants'` → memuat constraint `price > 0`, `stock >= 0`, unik `(product_id,size,color)`
- `cd backend && go build ./...` → sukses

## Selesai jika
- [ ] Empat tabel ada dengan constraint sesuai PLAN.md bagian 5
- [ ] Migrasi bisa naik-turun-naik
- [ ] Commit: `feat(db): tambah migrasi katalog dan stok`

## Jebakan umum
- Goose memerlukan baris `-- +goose Up` dan `-- +goose Down`; pernyataan SQL biasa tidak butuh `StatementBegin`.
- Jangan mengedit file migrasi yang sudah di-commit; tambah file baru jika perlu berubah.
- Kolom uang wajib `BIGINT`, bukan `INTEGER`.
