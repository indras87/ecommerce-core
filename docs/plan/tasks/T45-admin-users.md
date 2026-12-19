# T45: Admin: kelola user lewat Clerk Backend API

**Fase:** 13 | **Bergantung pada:** T44 | **Perkiraan:** 75 menit

## Tujuan
Empat endpoint admin (daftar, detail, buat, hapus user) di balik interface `UserDirectory` dengan implementasi Clerk dan fake.

## File
- Buat: `backend/internal/auth/directory.go`
- Buat: `backend/internal/auth/directory_clerk.go`
- Buat: `backend/internal/auth/directory_fake.go`
- Buat: `backend/internal/httpapi/users_admin.go`
- Buat: `backend/internal/httpapi/users_admin_test.go`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `backend/cmd/api/main.go`

## Langkah
1. `directory.go`: `type User struct{ ID, FirstName, LastName, Username, Email string; CreatedAt time.Time; Admin bool }`, `type CreateUser struct{ FirstName, LastName, Username, Email, Password string }`, `type Directory interface{ List(ctx, limit, offset int) ([]User, int64, error); Get(ctx, id string) (User, error); Create(ctx, CreateUser) (User, error); Delete(ctx, id string) error }`, `ErrUserNotFound`.
2. `directory_clerk.go`: implementasi dengan `github.com/clerk/clerk-sdk-go/v2/user` (`user.List`, `user.Get`, `user.Create`, `user.Delete`). VERIFIKASI SAAT IMPLEMENTASI nama field param (`ListParams`, `CreateParams`: `EmailAddresses`, `Password`, `Username`, `FirstName`, `LastName`) dengan `go doc github.com/clerk/clerk-sdk-go/v2/user.CreateParams`. Sumber: https://pkg.go.dev/github.com/clerk/clerk-sdk-go/v2/user. Error 404 Clerk → `ErrUserNotFound`.
3. `directory_fake.go`: in-memory untuk test.
4. Endpoint admin: `GET /api/admin/users?limit&offset` → `{items,total}`; `GET /api/admin/users/{id}`; `POST /api/admin/users` body `{"firstName":"Budi","lastName":"Santoso","username":"budi_s","emailAddress":["budi@example.com"],"password":"rahasia123"}` → 201 (validasi dari proyek lama: firstName/lastName/username 2–50 karakter, password 8–50, minimal satu email berformat valid); `DELETE /api/admin/users/{id}` → 204. Admin tidak boleh menghapus dirinya sendiri (409 `cannot_delete_self`). Tidak ditemukan → 404.
5. Test dengan fake: semua endpoint, validasi, 401/403, hapus diri sendiri ditolak, password tidak pernah muncul di respons.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 ./internal/auth/... ./internal/httpapi/...` → lulus
- `TestUsersAdminCRUD`, `TestUsersCannotDeleteSelf`, `TestUsersPasswordNotReturned` ada

## Selesai jika
- [ ] Empat endpoint user admin bekerja
- [ ] Pemanggilan Clerk berada di balik interface
- [ ] Commit: `feat(users): tambah kelola user admin lewat Clerk`

## Jebakan umum
- Jangan me-log password atau memasukkannya ke respons.
- Total dari Clerk bisa berupa `int64`; teruskan apa adanya.
