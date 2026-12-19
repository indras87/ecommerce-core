# T09: Kerangka HTTP: router, error, respons, pagination, health

**Fase:** 2 | **Bergantung pada:** T06 | **Perkiraan:** 75 menit

## Tujuan
Membuat router chi, middleware dasar, format error seragam, helper JSON dan pagination, serta endpoint `GET /health`.

## File
- Buat: `backend/internal/httpapi/router.go`
- Buat: `backend/internal/httpapi/respond.go`
- Buat: `backend/internal/httpapi/pagination.go`
- Buat: `backend/internal/httpapi/health.go`
- Buat: `backend/internal/httpapi/httpapi_test.go`
- Ubah: -

## Langkah
1. `go get github.com/go-chi/chi/v5 github.com/go-chi/cors`.
2. `respond.go`: `type APIError struct{ Status int; Code, Message string }` (implements `error`), `WriteJSON(w, status, v)`, `WriteError(w, err)` yang menulis `{"error":{"code":"...","message":"..."}}`; error bukan `*APIError` menjadi 500 `internal_error` (pesan generik, detail hanya ke log). `DecodeJSON(r, &dst) error`: batasi body 1 MB (`http.MaxBytesReader`), `DisallowUnknownFields`, error → `400 invalid_json`. Konstruktor: `ErrBadRequest(code,msg)`, `ErrNotFound(msg)` (`not_found`), `ErrConflict(code,msg)`, `ErrUnprocessable(code,msg)`.
3. `pagination.go`: `ParsePage(r) (limit, offset int, err error)`; default 20, maksimal 100, `offset >= 0`; nilai tidak valid → `400 invalid_pagination`. `type Page[T any] struct{ Items []T `json:"items"`; Total int64 `json:"total"` }` dengan `Items` tidak pernah `null` (ganti dengan slice kosong).
4. `router.go`: `NewRouter(deps Deps) http.Handler` memakai `chi.NewRouter()`, middleware `RequestID`, `RealIP`, logger `slog` (method, path, status, durasi), `Recoverer` versi sendiri yang mengembalikan 500 JSON, CORS dari `deps.CORSOrigins` (`AllowedMethods` GET POST PUT PATCH DELETE OPTIONS, header `Authorization`, `Content-Type`). `Deps` berisi pool dan field lain; field ditambah di task berikutnya. Rute 404 dan 405 juga memakai format error JSON.
5. `health.go`: `GET /health` → `{"status":"ok"}` setelah `pool.Ping`; jika gagal → 503 `db_unavailable`.
6. Test `httpapi_test.go` memakai `httptest`: health 200; rute tak dikenal → 404 JSON `not_found`; `ParsePage` default/maks/invalid; `DecodeJSON` menolak field tak dikenal; panic di handler → 500 JSON; header CORS muncul untuk origin yang diizinkan dan tidak untuk yang lain.

## Kode acuan
```go
type Deps struct {
	Pool        *pgxpool.Pool
	CORSOrigins []string
	// field lain ditambah di task berikutnya
}
```
Semua handler berbentuk `func(w http.ResponseWriter, r *http.Request)` dan mengembalikan error lewat `WriteError`, tanpa framework tambahan.

## Verifikasi
- `cd backend && go test -p 1 ./internal/httpapi/...` → lulus
- `TestHealth`, `TestNotFoundJSON`, `TestParsePage`, `TestRecoverer`, `TestCORS` ada

## Selesai jika
- [ ] Semua error API berformat `{"error":{"code","message"}}`
- [ ] `GET /health` bekerja
- [ ] Commit: `feat(httpapi): tambah router, format error, pagination dan health`

## Jebakan umum
- `json.Marshal` slice nil menghasilkan `null`; selalu inisialisasi slice kosong pada respons.
- Jangan bocorkan pesan error database ke client.
