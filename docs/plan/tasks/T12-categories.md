# T12: Kategori: query, service, endpoint publik dan admin

**Fase:** 3 | **Bergantung pada:** T11 | **Perkiraan:** 75 menit

## Tujuan
Membangun paket `catalog` untuk kategori dan empat endpoint kategori (satu publik, tiga admin: tambah, ubah, hapus; daftar admin memakai endpoint publik).

## File
- Buat: `backend/internal/db/queries/categories.sql`
- Buat: `backend/internal/catalog/category.go`
- Buat: `backend/internal/httpapi/categories.go`
- Buat: `backend/internal/httpapi/categories_test.go`
- Buat: `backend/internal/testutil/factory.go`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query sqlc di `categories.sql`: `ListCategories :many` (urut `name`), `GetCategoryBySlug :one`, `CreateCategory :one`, `UpdateCategory :one`, `DeleteCategory :execrows`. Jalankan `make sqlc`.
2. `catalog/category.go`: `type CategoryInput struct{ Name, Slug string }` dengan `Validate() error`: `name` 1–100 karakter (setelah trim), `slug` 1–100 dan cocok `^[a-z0-9]+(-[a-z0-9]+)*$`. Service `CreateCategory`, `UpdateCategory`, `DeleteCategory`, `ListCategories`. Pelanggaran unik slug (`pgconn.PgError` kode `23505`) → `409 slug_taken`. Hapus kategori yang masih dipakai produk (kode `23503`) → `409 category_in_use`. Id tidak ada → 404.
3. `httpapi/categories.go`: `GET /api/categories` (publik) → `{"items":[{"id":1,"name":"Kaos","slug":"kaos"}],"total":N}`; `POST /api/admin/categories` → 201 kategori baru; `PUT /api/admin/categories/{id}`; `DELETE /api/admin/categories/{id}` → 204. Route admin dibungkus `RequireAdmin`. Daftarkan di `router.go`; tambahkan field `Verifier auth.Verifier` ke `Deps`.
4. Buat `testutil/factory.go` dengan `MakeCategory(t, pool, slug string) int64` (insert langsung via SQL) untuk dipakai test berikutnya.
5. Test: daftar publik tanpa login 200; POST tanpa token 401, token user biasa 403, admin 201; validasi (nama kosong, slug `Kaos Polos`) → 400 `validation_error`; slug ganda 409; hapus kategori berisi produk 409; hapus yang tidak ada 404. Gunakan `auth.Fake`.

## Kode acuan
Format error validasi yang dipakai semua endpoint: `400` dengan `{"error":{"code":"validation_error","message":"slug: format tidak valid"}}`. Tambahkan helper `ErrValidation(field, msg)` di `httpapi/respond.go` jika belum ada.

## Verifikasi
- `cd backend && go test -p 1 ./internal/catalog/... ./internal/httpapi/...` → lulus
- `TestCategoriesPublicList`, `TestCategoriesAdminAuth`, `TestCategoriesValidation`, `TestCategoryInUse` ada

## Selesai jika
- [ ] Empat endpoint kategori bekerja dengan 401/403 yang benar
- [ ] Slug ganda dan kategori terpakai ditolak dengan 409
- [ ] Commit: `feat(catalog): tambah kategori publik dan admin`

## Jebakan umum
- Cek `errors.As(err, &pgErr)` dengan `*pgconn.PgError`, jangan membandingkan string pesan.
- `id` di path harus di-parse dengan `strconv.ParseInt`; nilai tidak valid → 404, bukan 500.
