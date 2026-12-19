package httpapi

import (
	"net/http"

	"ecommerce-core/backend/internal/auth"
)

func unauthorized() *APIError {
	return &APIError{http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu", nil}
}

// RequireUser menolak request tanpa token valid (401).
func RequireUser(v auth.Verifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := v.Verify(r)
			if !ok {
				WriteError(w, unauthorized())
				return
			}
			next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), p)))
		})
	}
}

// RequireAdmin menolak tanpa token (401) dan non-admin (403).
func RequireAdmin(v auth.Verifier) func(http.Handler) http.Handler {
	user := RequireUser(v)
	return func(next http.Handler) http.Handler {
		return user(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if p, _ := auth.FromContext(r.Context()); !p.Admin {
				WriteError(w, &APIError{http.StatusForbidden, "forbidden", "Akses ditolak", nil})
				return
			}
			next.ServeHTTP(w, r)
		}))
	}
}
