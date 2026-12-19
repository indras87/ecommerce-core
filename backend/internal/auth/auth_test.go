package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/httpapi"
)

var fake = auth.Fake{
	"user":  {UserID: "u1", Email: "u@x.id", Name: "U"},
	"admin": {UserID: "a1", Admin: true},
}

var ok = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.FromContext(r.Context())
	w.Write([]byte(p.UserID))
})

func call(mw func(http.Handler) http.Handler, authz string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "/", nil)
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	rec := httptest.NewRecorder()
	mw(ok).ServeHTTP(rec, req)
	return rec
}

func TestRequireUser401(t *testing.T) {
	mw := httpapi.RequireUser(fake)
	for _, h := range []string{"", "Bearer nope", "Basic user"} {
		if rec := call(mw, h); rec.Code != 401 {
			t.Errorf("%q: got %d", h, rec.Code)
		}
	}
	if rec := call(mw, "Bearer user"); rec.Code != 200 || rec.Body.String() != "u1" {
		t.Errorf("user: got %d %q", rec.Code, rec.Body.String())
	}
}

func TestRequireAdmin403(t *testing.T) {
	mw := httpapi.RequireAdmin(fake)
	if rec := call(mw, "Bearer user"); rec.Code != 403 {
		t.Errorf("got %d", rec.Code)
	}
	if rec := call(mw, ""); rec.Code != 401 {
		t.Errorf("got %d", rec.Code)
	}
}

func TestRequireAdminOK(t *testing.T) {
	if rec := call(httpapi.RequireAdmin(fake), "Bearer admin"); rec.Code != 200 || rec.Body.String() != "a1" {
		t.Errorf("got %d %q", rec.Code, rec.Body.String())
	}
}

// Token tanpa kunci valid harus ditolak tanpa panggilan jaringan.
func TestClerkVerifierRejectsMissingToken(t *testing.T) {
	v := auth.NewClerkVerifier("sk_test_dummy")
	if _, ok := v.Verify(httptest.NewRequest("GET", "/", nil)); ok {
		t.Fatal("tanpa header harus ditolak")
	}
}
