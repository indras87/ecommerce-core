# T11: Wiring `cmd/api`: server, migrate, graceful shutdown, check-deps

**Fase:** 2 | **Bergantung pada:** T10, T07 | **Perkiraan:** 60 menit

## Tujuan
Menyusun `cmd/api/main.go` sebagai satu-satunya tempat wiring (pool, provider, router), subcommand `migrate`, graceful shutdown, dan skrip `check-deps` yang menjaga domain bebas dari paket dummy.

## File
- Buat: `backend/scripts/check-deps.sh`
- Ubah: `backend/cmd/api/main.go`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `Makefile`

## Langkah
1. `main.go`: `config.Load` → `db.NewPool` → `auth.NewClerkVerifier` → `httpapi.NewRouter(Deps{...})` → `http.Server{Addr: cfg.HTTPAddr, Handler: router, ReadHeaderTimeout: 10s}`. Tangkap `SIGINT`/`SIGTERM` dengan `signal.NotifyContext`, lalu `server.Shutdown` dengan timeout 15 detik.
2. Subcommand: jika `os.Args[1] == "migrate"` → periksa SEBELUM `config.Load`: baca `DATABASE_URL` langsung dari env (error jika kosong), `db.Migrate(ctx, url)`, lalu keluar. Saat start normal juga jalankan `db.Migrate` sebelum listen (aman, idempotent).
3. Bagian wiring provider ditandai komentar `// WIRING: provider dipilih di sini` dan diisi di task T27 dan T25. Aturan: hanya file ini yang boleh mengimpor `internal/payment/dummy` dan `internal/shipping/dummy`.
4. Buat `backend/scripts/check-deps.sh` (lihat Kode acuan) dan ubah target `check-deps` di Makefile menjadi `cd backend && sh scripts/check-deps.sh`.

## Kode acuan
```sh
#!/bin/sh
# Gagal jika package selain cmd/* bergantung pada package dummy.
set -e
fail=0
for pkg in $(go list ./internal/... | grep -v '/dummy$'); do
  if go list -deps "$pkg" | grep -E 'internal/(payment|shipping)/dummy' >/dev/null; then
    echo "DILARANG: $pkg mengimpor package dummy"; fail=1
  fi
done
exit $fail
```
Package `internal/payment/dummy` dan `internal/shipping/dummy` dikecualikan dari loop karena memang berisi dummy.

## Verifikasi
- `make up && make migrate` → sukses
- `make dev-api` lalu `curl -s localhost:8080/health` → `{"status":"ok"}`
- `make check-deps` → exit 0
- `make check` → lulus

## Selesai jika
- [ ] Server naik dan health OK
- [ ] `make check-deps` ada dan lulus
- [ ] Commit: `feat(api): wiring server, migrate dan check-deps`

## Jebakan umum
- Jangan membuat provider dari dalam package domain; semua dibuat di `main`.
- `signal.NotifyContext` harus di-`stop()` dengan `defer`.
