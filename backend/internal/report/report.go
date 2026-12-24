// Package report meneruskan log error ke pemantau lewat protokol Sentry, tanpa data pribadi pembeli.
package report

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Hanya atribut ini yang boleh keluar server.
var allowed = map[string]bool{"orderId": true, "provider": true, "path": true, "error": true, "panic": true, "stack": true}

var (
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	phoneRe = regexp.MustCompile(`(\+?62|\b0)\d[\d -]{7,}\d`)
)

// Scrub mengganti email dan nomor telepon di teks bebas.
func Scrub(s string) string {
	return phoneRe.ReplaceAllString(emailRe.ReplaceAllString(s, "[email]"), "[telepon]")
}

// Sender mengirim satu laporan; pemanggil tidak boleh terhambat.
type Sender func(msg string, attrs map[string]string)

type handler struct {
	slog.Handler
	send  Sender
	attrs []slog.Attr
}

// Handler meneruskan setiap slog.Error ke send, lalu ke next seperti biasa.
func Handler(next slog.Handler, send Sender) slog.Handler { return &handler{Handler: next, send: send} }

func (h *handler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelError {
		out := map[string]string{}
		add := func(a slog.Attr) bool {
			if allowed[a.Key] {
				out[a.Key] = Scrub(a.Value.String())
			}
			return true
		}
		for _, a := range h.attrs {
			add(a)
		}
		r.Attrs(add)
		h.send(Scrub(r.Message), out)
	}
	return h.Handler.Handle(ctx, r)
}

func (h *handler) WithAttrs(as []slog.Attr) slog.Handler {
	return &handler{Handler: h.Handler.WithAttrs(as), send: h.send, attrs: append(append([]slog.Attr(nil), h.attrs...), as...)}
}

func (h *handler) WithGroup(name string) slog.Handler {
	return &handler{Handler: h.Handler.WithGroup(name), send: h.send, attrs: h.attrs}
}

// Sentry mengirim lewat antrean di latar belakang; antrean penuh berarti laporan dibuang, bukan menunggu.
func Sentry(dsn string) (Sender, error) {
	u, err := url.Parse(dsn)
	if err != nil || u.User == nil || u.Host == "" || strings.Trim(u.Path, "/") == "" {
		return nil, fmt.Errorf("SENTRY_DSN tidak valid")
	}
	endpoint := u.Scheme + "://" + u.Host + "/api/" + strings.Trim(u.Path, "/") + "/envelope/"
	auth := "Sentry sentry_version=7, sentry_key=" + u.User.Username()
	queue := make(chan []byte, 32)
	client := &http.Client{Timeout: 5 * time.Second}
	go func() {
		for body := range queue {
			req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
			if err != nil {
				continue
			}
			req.Header.Set("Content-Type", "application/x-sentry-envelope")
			req.Header.Set("X-Sentry-Auth", auth)
			// Gagal kirim tidak di-log lewat slog.Error: itu akan memicu laporan lagi.
			if res, err := client.Do(req); err == nil {
				_ = res.Body.Close()
			}
		}
	}()
	return func(msg string, attrs map[string]string) {
		event, err := json.Marshal(map[string]any{"message": msg, "level": "error", "platform": "go", "extra": attrs})
		if err != nil {
			return
		}
		body := append([]byte("{}\n{\"type\":\"event\"}\n"), event...)
		select {
		case queue <- append(body, '\n'):
		default:
		}
	}, nil
}
