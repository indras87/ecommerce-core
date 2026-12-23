package dummy

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

//go:embed page.html
var pageHTML string

var payPage = template.Must(template.New("pay").Parse(pageHTML))

var wib = time.FixedZone("WIB", 7*3600)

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

// Handler melayani halaman pilih metode dan bayar dummy. Dipasang di prefix /dummy/payments.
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
	reference, query := chi.URLParam(r, "reference"), r.URL.Query()
	// link membuat URL halaman ini untuk metode tertentu; kosong berarti kembali ke daftar.
	link := func(id string) string {
		q := url.Values{}
		for _, k := range []string{"amount", "return", "expires"} {
			if v := query.Get(k); v != "" {
				q.Set(k, v)
			}
		}
		if id != "" {
			q.Set("method", id)
		}
		return "?" + q.Encode()
	}
	data := map[string]any{
		"Reference": reference, "Amount": formatRupiah(amount), "AmountRaw": amount, "Return": query.Get("return"), "BackURL": link(""),
	}
	if t, err := time.Parse(time.RFC3339, query.Get("expires")); err == nil {
		data["Expires"], data["ExpiresUnix"] = t.In(wib).Format("15.04")+" WIB", t.Unix()
	}
	if m := findMethod(query.Get("method")); m != nil {
		data["Method"] = m
		if m.CodeLabel != "" {
			data["Code"] = sampleCode(reference, m.ID)
		}
		if m.ID == "qris" {
			data["QR"] = sampleQR(reference)
		}
	} else {
		list := groups()
		for _, g := range list {
			for i := range g.Methods {
				g.Methods[i].URL = link(g.Methods[i].ID)
			}
		}
		data["Groups"] = list
	}
	var buf bytes.Buffer
	err = payPage.Execute(&buf, data)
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
	pl := payload{Reference: chi.URLParam(r, "reference"), Status: status, Amount: amount}
	if m := findMethod(r.PostFormValue("method")); m != nil {
		pl.Method = m.Name
	}
	body, err := json.Marshal(pl)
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
