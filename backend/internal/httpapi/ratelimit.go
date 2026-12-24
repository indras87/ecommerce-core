package httpapi

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"ecommerce-core/backend/internal/auth"
)

// limiter menghitung permintaan per kunci dalam satu jendela waktu; hitungan dikosongkan saat jendela berganti.
// ponytail: disimpan di memori satu proses. Kalau API dijalankan lebih dari satu, pindahkan ke PostgreSQL.
type limiter struct {
	limit  int
	window time.Duration
	clock  func() time.Time

	mu    sync.Mutex
	start time.Time
	count map[string]int
}

func newLimiter(limit int, window time.Duration, clock func() time.Time) *limiter {
	return &limiter{limit: limit, window: window, clock: clock}
}

func (l *limiter) allow(key string) (ok bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.clock()
	if start := now.Truncate(l.window); !start.Equal(l.start) {
		l.start, l.count = start, map[string]int{}
	}
	if l.count[key] >= l.limit {
		return false, l.start.Add(l.window).Sub(now)
	}
	l.count[key]++
	return true, 0
}

// limitBy menolak dengan 429 bila kunci melewati batas. Kunci "" tidak dibatasi; l nil mematikan pembatas.
func limitBy(l *limiter, key func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if l == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if k := key(r); k != "" {
				if ok, wait := l.allow(k); !ok {
					secs := strconv.Itoa(max(1, int(math.Ceil(wait.Seconds()))))
					w.Header().Set("Retry-After", secs)
					WriteError(w, &APIError{http.StatusTooManyRequests, "rate_limited", "Terlalu banyak percobaan. Coba lagi dalam " + secs + " detik.", nil})
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func byUser(r *http.Request) string {
	p, _ := auth.FromContext(r.Context())
	return p.UserID
}

// byIP kosong untuk panggilan tanpa header proxy, yaitu halaman yang disusun server toko.
func byIP(r *http.Request) string { return middleware.GetClientIP(r.Context()) }
