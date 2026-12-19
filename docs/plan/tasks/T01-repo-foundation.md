# T01: Fondasi repo: docker compose, Makefile, .gitignore

**Fase:** 0 | **Bergantung pada:** - | **Perkiraan:** 45 menit

## Tujuan
Menyiapkan kerangka repo: PostgreSQL (dev dan test) dan Mailpit lewat docker compose, Makefile dengan semua target, dan `.gitignore`.

## File
- Buat: `docker-compose.yml`
- Buat: `docker/initdb/01-test-db.sql`
- Buat: `Makefile`
- Buat: `.gitignore`
- Buat: `README.md`
- Ubah: -

## Langkah
1. Buat `docker-compose.yml` dengan dua service. `postgres`: image `postgres:17-alpine`, port `5432:5432`, env `POSTGRES_USER=ecommerce`, `POSTGRES_PASSWORD=ecommerce`, `POSTGRES_DB=ecommerce`, volume bernama `pgdata`, mount `./docker/initdb:/docker-entrypoint-initdb.d:ro`, healthcheck `pg_isready -U ecommerce`. `mailpit`: image `axllent/mailpit`, port `1025:1025` dan `8025:8025`.
2. Buat `docker/initdb/01-test-db.sql` berisi satu baris `CREATE DATABASE ecommerce_test;`. Skrip ini hanya jalan saat volume baru dibuat.
3. Buat `Makefile` (`.PHONY` untuk semua target) dengan target: `up` (`docker compose up -d --wait`), `down` (`docker compose down`), `migrate` (`cd backend && set -a && . ./.env && set +a && go run ./cmd/api migrate`, subcommand dibuat di task T11), `seed` (`cd backend && set -a && . ./.env && set +a && go run ./cmd/seed`), `sqlc` (`cd backend && go tool sqlc generate`), `dev-api`, `dev-store`, `dev-admin`, `test`, `lint`, `check`.
4. `dev-api`: muat `backend/.env` lalu jalankan API: `cd backend && set -a && . ./.env && set +a && go run ./cmd/api`. `dev-store`: `pnpm --dir web/store dev`. `dev-admin`: `pnpm --dir web/admin dev`.
5. `test`: `test-api` dan `test-web`. `test-api` = `cd backend && go test -p 1 ./...` (flag `-p 1` wajib karena semua package berbagi satu database test). `test-web` = `if [ -d web ]; then pnpm --dir web -r --if-present test; fi`.
6. `lint`: `cd backend && go vet ./... && test -z "$$(gofmt -l .)"` lalu `if [ -d web ]; then pnpm --dir web -r --if-present lint; fi`. `check`: jalankan berurutan `lint`, `test`, `check-deps`, dan `check-web` (`if [ -d web ]; then pnpm --dir web -r --if-present check; fi`). Target `check-deps` dan `check-guards` dibuat di task T11 dan T52; sementara tulis keduanya sebagai `@echo skip` supaya `make check` tidak error.
7. Buat `.gitignore`: `node_modules/`, `dist/`, `.astro/`, `.env`, `.env.*` (kecuali `!.env.example`), `backend/bin/`, `coverage/`, `.DS_Store`, `*.log`.
8. Buat `README.md` sementara berisi nama proyek dan satu paragraf. Isi lengkapnya ditulis di task T73.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `docker compose config -q` → tanpa error
- `make up` → postgres dan mailpit berstatus healthy/running
- `docker compose exec postgres psql -U ecommerce -d ecommerce_test -c 'select 1'` → mengembalikan 1
- `make check` → selesai tanpa error (semua langkah dilewati dengan aman karena belum ada kode)

## Selesai jika
- [ ] Database `ecommerce` dan `ecommerce_test` sama-sama bisa dibuka
- [ ] `make check` lulus
- [ ] Commit: `chore: tambah docker compose, Makefile dan gitignore`

## Jebakan umum
- Skrip di `initdb` tidak jalan jika volume `pgdata` sudah ada. Jika `ecommerce_test` tidak ada, jalankan `docker compose down -v` lalu `make up`.
- Makefile wajib memakai TAB, bukan spasi, untuk baris perintah.
- Di Makefile, `$` untuk shell ditulis `$$`.
