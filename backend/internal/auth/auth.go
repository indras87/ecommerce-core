// Package auth berisi identitas pengguna (Principal) dan verifikasi token.
package auth

import (
	"context"
	"net/http"
	"strings"
)

type Principal struct {
	UserID, Email, Name string
	Admin               bool
}

// Verifier memeriksa token pada request. Mengembalikan false jika token tidak ada atau tidak valid.
type Verifier interface {
	Verify(r *http.Request) (Principal, bool)
}

type ctxKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

// Fake memetakan token bearer ke Principal. Dipakai di test.
type Fake map[string]Principal

func (f Fake) Verify(r *http.Request) (Principal, bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return Principal{}, false
	}
	p, ok := f[token]
	return p, ok
}
