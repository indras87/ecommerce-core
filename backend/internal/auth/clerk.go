package auth

import (
	"context"
	"net/http"
	"net/http/httptest"

	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
)

// customClaims adalah claim sesi kustom (lihat PLAN.md bagian 13).
type customClaims struct {
	Metadata struct {
		Role string `json:"role"`
	} `json:"metadata"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type clerkVerifier struct {
	mw func(http.Handler) http.Handler
}

// NewClerkVerifier memverifikasi token sesi Clerk. Jika authorizedParties tidak kosong
// (origin dari CORS_ALLOWED_ORIGINS), claim azp token harus salah satunya. Token tanpa
// azp lolos karena SDK Clerk memperlakukan claim itu opsional.
// opts hanya untuk test (misalnya JWKSClient).
func NewClerkVerifier(secretKey string, authorizedParties []string, opts ...clerkhttp.AuthorizationOption) Verifier {
	clerk.SetKey(secretKey)
	all := append([]clerkhttp.AuthorizationOption{
		clerkhttp.CustomClaimsConstructor(func(context.Context) any { return &customClaims{} }),
		clerkhttp.AuthorizationFailureHandler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})),
		clerkhttp.AuthorizedPartyMatches(authorizedParties...),
	}, opts...)
	return &clerkVerifier{mw: clerkhttp.WithHeaderAuthorization(all...)}
}

func (c *clerkVerifier) Verify(r *http.Request) (Principal, bool) {
	var out Principal
	ok := false
	c.mw(http.HandlerFunc(func(_ http.ResponseWriter, r2 *http.Request) {
		claims, has := clerk.SessionClaimsFromContext(r2.Context())
		if !has {
			return
		}
		out = Principal{UserID: claims.Subject}
		if cc, _ := claims.Custom.(*customClaims); cc != nil {
			out.Email, out.Name, out.Admin = cc.Email, cc.Name, cc.Metadata.Role == "admin"
		}
		ok = out.UserID != ""
	})).ServeHTTP(httptest.NewRecorder(), r)
	return out, ok
}
