package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ecommerce-core/backend/internal/auth"
)

// Permintaan di sini sengaja ditolak validasi (400) sebelum menyentuh database: yang diuji hanya hitungannya.
func limitedRouter(proxies int, clock func() time.Time) http.Handler {
	return NewRouter(Deps{RateLimit: true, TrustedProxies: proxies, Clock: clock,
		Verifier: auth.Fake{"user": {UserID: "u1"}, "other": {UserID: "u2"}}})
}

func post(h http.Handler, path, token, xff string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(`{}`))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRateLimitVoucher(t *testing.T) {
	now := time.Date(2030, 1, 1, 10, 0, 5, 0, time.UTC)
	h := limitedRouter(0, func() time.Time { return now })
	for i := range 10 {
		if rec := post(h, "/api/vouchers/check", "user", ""); rec.Code != 400 {
			t.Fatalf("permintaan %d: %d", i+1, rec.Code)
		}
	}
	rec := post(h, "/api/vouchers/check", "user", "")
	wait, _ := strconv.Atoi(rec.Header().Get("Retry-After"))
	if rec.Code != 429 || errCode(t, rec) != "rate_limited" || wait < 1 || wait > 60 {
		t.Fatalf("ke-11: %d retry=%d %s", rec.Code, wait, rec.Body.String())
	}
	if rec := post(h, "/api/vouchers/check", "other", ""); rec.Code != 400 {
		t.Errorf("pengguna lain ikut terblokir: %d", rec.Code)
	}
	now = now.Add(time.Minute)
	if rec := post(h, "/api/vouchers/check", "user", ""); rec.Code != 400 {
		t.Errorf("setelah semenit: %d", rec.Code)
	}
}

func TestRateLimitIgnoresSpoofedIP(t *testing.T) {
	h := limitedRouter(1, func() time.Time { return time.Unix(1000, 0) })
	for i := range 120 {
		if rec := post(h, "/api/cart/validate", "", fmt.Sprintf("9.9.%d.1, 1.2.3.4", i)); rec.Code != 400 {
			t.Fatalf("permintaan %d: %d", i+1, rec.Code)
		}
	}
	if rec := post(h, "/api/cart/validate", "", "8.8.8.8, 1.2.3.4"); rec.Code != 429 {
		t.Errorf("header palsu lolos: %d", rec.Code)
	}
	if rec := post(h, "/api/cart/validate", "", "5.6.7.8"); rec.Code != 400 {
		t.Errorf("alamat lain: %d", rec.Code)
	}
}

// Halaman yang disusun server toko memanggil API tanpa header proxy; tidak boleh terhitung satu alamat.
func TestRateLimitSkipsServerSideCalls(t *testing.T) {
	for _, proxies := range []int{0, 1} {
		h := limitedRouter(proxies, func() time.Time { return time.Unix(1000, 0) })
		for range 200 {
			if rec := post(h, "/api/cart/validate", "", ""); rec.Code != 400 {
				t.Fatalf("proxies=%d: %d", proxies, rec.Code)
			}
		}
	}
}

func TestLimiterConcurrent(t *testing.T) {
	l := newLimiter(10, time.Minute, func() time.Time { return time.Unix(1000, 0) })
	var passed atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if ok, _ := l.allow("a"); ok {
				passed.Add(1)
			}
		})
	}
	wg.Wait()
	if passed.Load() != 10 {
		t.Errorf("lolos %d", passed.Load())
	}
}
