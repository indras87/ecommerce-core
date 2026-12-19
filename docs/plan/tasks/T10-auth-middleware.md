# T10: Auth Clerk: middleware, 401 dan 403

**Fase:** 2 | **Bergantung pada:** T09 | **Perkiraan:** 60 menit

## Tujuan
Membuat paket `internal/auth` dengan `Principal`, interface `Verifier`, implementasi Clerk, dan middleware `RequireUser`/`RequireAdmin`.

## File
- Buat: `backend/internal/auth/auth.go`
- Buat: `backend/internal/auth/clerk.go`
- Buat: `backend/internal/auth/auth_test.go`
- Buat: `backend/internal/httpapi/auth_mw.go`
- Ubah: -

## Langkah
1. `go get github.com/clerk/clerk-sdk-go/v2`.
2. `auth.go`: `type Principal struct{ UserID, Email, Name string; Admin bool }`; `type Verifier interface{ Verify(r *http.Request) (Principal, bool) }` — mengembalikan `false` jika token tidak ada atau tidak valid; `FromContext(ctx) (Principal, bool)` dan `WithPrincipal(ctx, p) context.Context`.
3. `clerk.go`: `NewClerkVerifier(secretKey string) Verifier`. Panggil `clerk.SetKey(secretKey)`. Verifier membungkus `clerkhttp.WithHeaderAuthorization(clerkhttp.CustomClaimsConstructor(...), clerkhttp.AuthorizationFailureHandler(...))` lalu membaca `clerk.SessionClaimsFromContext`. Lihat Kode acuan. Claim kustom: `metadata.role`, `email`, `name`.
4. `httpapi/auth_mw.go`: `RequireUser(v auth.Verifier) func(http.Handler) http.Handler` → tanpa principal: `401 unauthorized`; `RequireAdmin(v)` → tanpa principal 401, principal bukan admin 403 `forbidden`. Principal disimpan di context dengan `auth.WithPrincipal`.
5. Tulis `auth_test.go` dengan `FakeVerifier` (map token → Principal) yang juga diekspor sebagai `auth.Fake` untuk test lain: tanpa header → 401; token tak dikenal → 401; user biasa ke rute admin → 403; admin → 200; user biasa ke rute user → 200.

## Kode acuan
Sumber: https://pkg.go.dev/github.com/clerk/clerk-sdk-go/v2/http dan https://clerk.com/docs/reference/backend/go (VERIFIKASI SAAT IMPLEMENTASI: nama field `Custom` pada `clerk.SessionClaims`; cek dengan `go doc github.com/clerk/clerk-sdk-go/v2.SessionClaims`).
```go
type customClaims struct {
	Metadata struct{ Role string `json:"role"` } `json:"metadata"`
	Email    string `json:"email"`
	Name     string `json:"name"`
}

func (c *clerkVerifier) Verify(r *http.Request) (Principal, bool) {
	var out Principal
	ok := false
	mw := clerkhttp.WithHeaderAuthorization(
		clerkhttp.CustomClaimsConstructor(func(context.Context) any { return &customClaims{} }),
		clerkhttp.AuthorizationFailureHandler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})),
	)
	mw(http.HandlerFunc(func(_ http.ResponseWriter, r2 *http.Request) {
		claims, has := clerk.SessionClaimsFromContext(r2.Context())
		if !has {
			return
		}
		cc, _ := claims.Custom.(*customClaims)
		out = Principal{UserID: claims.Subject}
		if cc != nil {
			out.Email, out.Name, out.Admin = cc.Email, cc.Name, cc.Metadata.Role == "admin"
		}
		ok = true
	})).ServeHTTP(httptest.NewRecorder(), r)
	return out, ok
}
```
Jika membungkus middleware seperti ini terasa janggal, alternatifnya memasang `WithHeaderAuthorization` sekali di router lalu membaca claims di `RequireUser`. Pilih satu, tes dengan `Fake` tetap sama.

## Verifikasi
- `cd backend && go test ./internal/auth/... ./internal/httpapi/...` → lulus
- Test `TestRequireUser401`, `TestRequireAdmin403`, `TestRequireAdminOK` ada

## Selesai jika
- [ ] 401 untuk tanpa/invalid token, 403 untuk bukan admin
- [ ] `auth.Fake` tersedia untuk test handler
- [ ] Commit: `feat(auth): tambah middleware Clerk dengan 401 dan 403`

## Jebakan umum
- Role admin dibaca dari `metadata.role` (custom session claim), bukan dari field lain.
- Email dan nama pelanggan datang dari claim `email` dan `name` (diatur di Clerk, lihat PLAN.md bagian 13).
