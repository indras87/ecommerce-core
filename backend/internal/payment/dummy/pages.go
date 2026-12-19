package dummy

import (
	"bytes"
	"encoding/json"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

var payPage = template.Must(template.New("pay").Parse(`<!doctype html>
<html lang="id"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Pembayaran Dummy</title>
<style>body{font-family:system-ui,sans-serif;max-width:420px;margin:3rem auto;padding:0 1rem}
button{padding:.6rem 1rem;margin:.25rem .25rem 0 0;cursor:pointer}</style></head>
<body><h1>Pembayaran Dummy</h1>
<p>Referensi: <strong>{{.Reference}}</strong></p>
<p>Jumlah: <strong>{{.Amount}}</strong></p>
<form method="post" action="/dummy/payments/{{.Reference}}/notify">
<input type="hidden" name="amount" value="{{.AmountRaw}}">
<input type="hidden" name="return" value="{{.Return}}">
<button type="submit" name="status" value="paid">Bayar</button>
<button type="submit" name="status" value="failed">Gagal</button>
<button type="submit" name="status" value="expired">Kedaluwarsa</button>
</form></body></html>`))

// formatRupiah menulis 205000 sebagai "Rp205.000".
func formatRupiah(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-Rp" + b.String()
	}
	return "Rp" + b.String()
}

// Handler melayani halaman bayar dummy. Dipasang di prefix /dummy/payments.
func (p *Provider) Handler() http.Handler {
	r := chi.NewRouter()
	r.Get("/{reference}", p.page)
	r.Post("/{reference}/notify", p.notify)
	return r
}

func (p *Provider) page(w http.ResponseWriter, r *http.Request) {
	amount, err := strconv.ParseInt(r.URL.Query().Get("amount"), 10, 64)
	if err != nil || amount < 0 {
		http.Error(w, "jumlah tidak valid", http.StatusBadRequest)
		return
	}
	var buf bytes.Buffer
	err = payPage.Execute(&buf, map[string]any{
		"Reference": chi.URLParam(r, "reference"), "Amount": formatRupiah(amount),
		"AmountRaw": amount, "Return": r.URL.Query().Get("return"),
	})
	if err != nil {
		http.Error(w, "gagal menampilkan halaman", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

// safeReturn mengembalikan URL tujuan hanya jika schema dan host-nya sama persis dengan StoreURL.
func (p *Provider) safeReturn(raw string) (string, bool) {
	store, err := url.Parse(p.StoreURL)
	if err != nil || store.Host == "" {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Scheme != store.Scheme || u.Host != store.Host {
		return "", false
	}
	return u.String(), true
}

func (p *Provider) notify(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "form tidak valid", http.StatusBadRequest)
		return
	}
	status := r.PostFormValue("status")
	amount, err := strconv.ParseInt(r.PostFormValue("amount"), 10, 64)
	if !validStatus(status) || err != nil || amount < 0 {
		http.Error(w, "status atau jumlah tidak valid", http.StatusBadRequest)
		return
	}
	body, err := json.Marshal(payload{Reference: chi.URLParam(r, "reference"), Status: status, Amount: amount})
	if err != nil {
		http.Error(w, "gagal menyusun notifikasi", http.StatusInternalServerError)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, p.PostURL, bytes.NewReader(body))
	if err != nil {
		http.Error(w, "gagal menyusun notifikasi", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(signatureHeader, p.sign(body))
	resp, err := p.Client.Do(req)
	if err != nil {
		slog.Error("kirim notifikasi dummy gagal", "error", err)
		http.Error(w, "gagal mengirim notifikasi", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode/100 != 2 {
		slog.Error("webhook pembayaran menolak notifikasi dummy", "status", resp.StatusCode)
		http.Error(w, "notifikasi ditolak backend", http.StatusBadGateway)
		return
	}
	if dest, ok := p.safeReturn(r.PostFormValue("return")); ok {
		http.Redirect(w, r, dest, http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("Selesai"))
}
