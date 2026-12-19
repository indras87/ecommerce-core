package auth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/clerktest"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
	"github.com/clerk/clerk-sdk-go/v2/jwks"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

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
	v := auth.NewClerkVerifier("sk_test_dummy", nil)
	if _, ok := v.Verify(httptest.NewRequest("GET", "/", nil)); ok {
		t.Fatal("tanpa header harus ditolak")
	}
}

// Token bertanda tangan valid dengan azp di luar daftar origin harus ditolak.
func TestClerkVerifierAuthorizedParty(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: key},
		(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", "kid1"),
	)
	if err != nil {
		t.Fatal(err)
	}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(clerktest.ConvertToJWKS(t, &key.PublicKey, "kid1"))
	}))
	defer api.Close()
	client := &jwks.Client{Backend: clerk.NewBackend(&clerk.BackendConfig{HTTPClient: api.Client(), URL: &api.URL})}
	v := auth.NewClerkVerifier("sk_test_dummy", []string{"http://localhost:4321", "http://localhost:4322"}, clerkhttp.JWKSClient(client))

	token := func(azp string) string {
		c := map[string]any{"sub": "user_1", "sid": "sess_1", "iss": "https://clerk.example.com", "exp": time.Now().Add(time.Hour).Unix()}
		if azp != "" {
			c["azp"] = azp
		}
		s, err := jwt.Signed(signer).Claims(c).Serialize()
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, tc := range []struct {
		azp  string
		want bool
	}{
		{"http://localhost:4321", true},
		{"http://localhost:4322", true},
		{"http://evil.example", false},
		{"", true}, // shortcut SDK: azp kosong lolos
	} {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer "+token(tc.azp))
		p, ok := v.Verify(req)
		if ok != tc.want || (ok && p.UserID != "user_1") {
			t.Errorf("azp %q: ok=%v want %v", tc.azp, ok, tc.want)
		}
	}
}
