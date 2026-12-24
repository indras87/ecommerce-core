package report

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReportFiltersPersonalDataAndOnlyErrors(t *testing.T) {
	var got []map[string]string
	var msgs []string
	log := slog.New(Handler(slog.NewTextHandler(io.Discard, nil), func(m string, a map[string]string) { msgs, got = append(msgs, m), append(got, a) }))
	log.Info("request", "path", "/x")
	log.Warn("waspada")
	log.With("provider", "dummy").Error("kirim email gagal", "to", "rani@x.id", "error", "tolak rani@x.id di 081234567890", "orderId", 7)
	if len(got) != 1 || got[0]["to"] != "" || got[0]["error"] != "tolak [email] di [telepon]" || got[0]["orderId"] != "7" || got[0]["provider"] != "dummy" {
		t.Errorf("%v %v", msgs, got)
	}
}

func TestSentrySendsAndNeverBlocks(t *testing.T) {
	seen := make(chan string, 100)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		seen <- r.URL.Path + " " + r.Header.Get("X-Sentry-Auth") + " " + string(b)
		<-release
	}))
	defer srv.Close()
	defer close(release)
	send, err := Sentry(strings.Replace(srv.URL, "://", "://kunci@", 1) + "/42")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	for range 100 {
		send("x", map[string]string{"path": "/y"})
	}
	if time.Since(start) > time.Second {
		t.Error("pengirim menahan pemanggil")
	}
	select {
	case s := <-seen:
		if !strings.HasPrefix(s, "/api/42/envelope/ ") || !strings.Contains(s, "sentry_key=kunci") || !strings.Contains(s, `"message":"x"`) {
			t.Error(s)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("tidak terkirim")
	}
	if _, err := Sentry("bukan-dsn"); err == nil {
		t.Error("DSN salah harus ditolak")
	}
}
