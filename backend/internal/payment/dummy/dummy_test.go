package dummy

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"ecommerce-core/backend/internal/payment"
)

const secret = "test-secret"

func notifyReq(t *testing.T, body, sig string) *http.Request {
	t.Helper()
	r := httptest.NewRequest("POST", "/webhooks/payments/dummy", strings.NewReader(body))
	r.Header.Set(signatureHeader, sig)
	return r
}

func TestDummyCreatePayment(t *testing.T) {
	p := New(secret, "http://localhost:8080/", "http://localhost:4321", "")
	exp := time.Now().Add(time.Minute)
	got, err := p.CreatePayment(context.Background(), payment.CreateRequest{
		Reference: "PAY-abc", Amount: 205000, ExpiresAt: exp, ReturnURL: "http://localhost:4321/orders/1/result?a=b",
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(got.RedirectURL)
	if err != nil || u.Path != "/dummy/payments/PAY-abc" || u.Query().Get("amount") != "205000" ||
		u.Query().Get("return") != "http://localhost:4321/orders/1/result?a=b" || u.Host != "localhost:8080" {
		t.Fatalf("redirect: %q (%v)", got.RedirectURL, err)
	}
	if got.ProviderRef != "DMYPAY-PAY-abc" || !got.ExpiresAt.Equal(exp) {
		t.Fatalf("payment: %+v", got)
	}
}

func TestDummyParseNotificationSignature(t *testing.T) {
	p := New(secret, "http://x", "http://s", "")
	body := `{"reference":"PAY-1","status":"paid","amount":99000}`
	n, err := p.ParseNotification(notifyReq(t, body, p.sign([]byte(body))))
	if err != nil || n.Kind != payment.KindPayment || n.Reference != "PAY-1" || n.Status != "paid" || n.Amount != 99000 {
		t.Fatalf("valid: %+v %v", n, err)
	}
	other := New("lain", "http://x", "http://s", "")
	for name, sig := range map[string]string{"rahasia lain": other.sign([]byte(body)), "bukan hex": "zz", "kosong": ""} {
		if _, err := p.ParseNotification(notifyReq(t, body, sig)); !errors.Is(err, payment.ErrInvalidSignature) {
			t.Errorf("%s: want ErrInvalidSignature, got %v", name, err)
		}
	}
	// body diubah setelah ditandatangani
	if _, err := p.ParseNotification(notifyReq(t, strings.Replace(body, "99000", "1", 1), p.sign([]byte(body)))); !errors.Is(err, payment.ErrInvalidSignature) {
		t.Errorf("body dimodifikasi harus ditolak: %v", err)
	}
	bad := `{"reference":"PAY-1","status":"refunded","amount":1}`
	if _, err := p.ParseNotification(notifyReq(t, bad, p.sign([]byte(bad)))); err == nil || errors.Is(err, payment.ErrInvalidSignature) {
		t.Errorf("status di luar daftar harus error biasa: %v", err)
	}
}

func getPage(p *Provider, target string) (int, string) {
	rec := httptest.NewRecorder()
	p.Handler().ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
	return rec.Code, rec.Body.String()
}

func TestDummyPagePilihMetode(t *testing.T) {
	p := New(secret, "http://x", "http://s", "")
	const base = "/PAY-abc?amount=205000&return=http%3A%2F%2Fs%2Fok&expires=2026-01-02T03%3A04%3A00Z"
	code, body := getPage(p, base)
	if code != 200 || strings.Contains(body, `value="paid"`) {
		t.Fatalf("daftar metode belum boleh bisa dibayar: %d", code)
	}
	for _, want := range []string{"Rp205.000", "PAY-abc", "10.04 WIB", "Mode simulasi"} {
		if !strings.Contains(body, want) {
			t.Errorf("halaman tidak memuat %q", want)
		}
	}
	// Tiap metode di daftar harus bisa dibuka dan dibayar, dengan jumlah dan tujuan yang tetap.
	n := 0
	for _, g := range groups() {
		for _, m := range g.Methods {
			n++
			if !strings.Contains(body, "method="+m.ID+"&amp;") {
				t.Errorf("tautan %s tidak ada", m.ID)
			}
			code, detail := getPage(p, base+"&method="+m.ID)
			for _, want := range []string{m.Name, `value="paid"`, `value="failed"`, `value="expired"`, `action="/dummy/payments/PAY-abc/notify"`, `name="amount" value="205000"`, `name="return" value="http://s/ok"`} {
				if code != 200 || !strings.Contains(detail, want) {
					t.Errorf("%s: %d tidak memuat %q", m.ID, code, want)
				}
			}
			if strings.Contains(detail, "<b data-code>") != (m.CodeLabel != "") {
				t.Errorf("%s: kode bayar salah tampil", m.ID)
			}
		}
	}
	if n < 10 {
		t.Errorf("hanya %d metode", n)
	}
	if _, body := getPage(p, base+"&method=tidak-ada"); strings.Contains(body, `value="paid"`) {
		t.Error("metode tidak dikenal harus kembali ke daftar")
	}
	if code, _ := getPage(p, "/PAY-abc?amount=abc"); code != 400 {
		t.Errorf("amount tidak valid harus 400, got %d", code)
	}
	if _, body := getPage(p, `/PAY-abc?amount=1&method=qris&return=%22%3E%3Cscript%3Ealert(1)%3C/script%3E`); strings.Contains(body, "<script>alert(1)") {
		t.Error("return tidak di-escape")
	}
}

// webhookRecorder meniru webhook backend dan menyimpan request terakhir.
type webhookRecorder struct {
	body, sig string
	status    int
}

func (w *webhookRecorder) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	w.body, w.sig = string(b), r.Header.Get(signatureHeader)
	rw.WriteHeader(w.status)
}

func postNotify(p *Provider, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/PAY-abc/notify", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	p.Handler().ServeHTTP(rec, req)
	return rec
}

func TestDummyNotifySignsAndRedirects(t *testing.T) {
	hook := &webhookRecorder{status: 200}
	srv := httptest.NewServer(hook)
	defer srv.Close()
	p := New(secret, "http://x", "http://localhost:4321", srv.URL)

	rec := postNotify(p, url.Values{"status": {"paid"}, "amount": {"205000"}, "method": {"bca_va"}, "return": {"http://localhost:4321/orders/1/result"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "http://localhost:4321/orders/1/result" {
		t.Fatalf("redirect: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if hook.sig != p.sign([]byte(hook.body)) {
		t.Fatal("tanda tangan webhook tidak cocok dengan body")
	}
	var got payload
	if err := json.Unmarshal([]byte(hook.body), &got); err != nil || got != (payload{"PAY-abc", "paid", 205000, "BCA Virtual Account"}) {
		t.Fatalf("body webhook: %q %v", hook.body, err)
	}
	// provider yang sama harus bisa mem-parse notifikasi yang ia kirim
	if n, err := p.ParseNotification(notifyReq(t, hook.body, hook.sig)); err != nil || n.Method != "BCA Virtual Account" {
		t.Fatalf("round trip: %+v %v", n, err)
	}

	for name, form := range map[string]url.Values{
		"status salah": {"status": {"refunded"}, "amount": {"1"}},
		"amount salah": {"status": {"paid"}, "amount": {"x"}},
	} {
		if rec := postNotify(p, form); rec.Code != 400 {
			t.Errorf("%s: want 400, got %d", name, rec.Code)
		}
	}

	hook.status = 400 // webhook menolak (mis. amount_mismatch): jangan pura-pura sukses
	if rec := postNotify(p, url.Values{"status": {"paid"}, "amount": {"1"}, "return": {"http://localhost:4321/x"}}); rec.Code != http.StatusBadGateway {
		t.Errorf("webhook menolak: want 502, got %d", rec.Code)
	}
}

func TestDummyNoOpenRedirect(t *testing.T) {
	srv := httptest.NewServer(&webhookRecorder{status: 200})
	defer srv.Close()
	p := New(secret, "http://x", "http://localhost:4321", srv.URL)
	for _, ret := range []string{
		"https://evil.example/x",
		"http://localhost:4321.evil.example/x", // awalan sama, host berbeda
		"http://localhost:4321@evil.example/x",
		"//evil.example/x",
		"javascript:alert(1)",
		"https://localhost:4321/x", // schema berbeda
		"",
	} {
		rec := postNotify(p, url.Values{"status": {"paid"}, "amount": {"1"}, "return": {ret}})
		if rec.Code != 200 || rec.Header().Get("Location") != "" || !strings.Contains(rec.Body.String(), "Selesai") {
			t.Errorf("return %q: code %d location %q body %q", ret, rec.Code, rec.Header().Get("Location"), rec.Body.String())
		}
	}
}

func TestDummyRefundSucceeded(t *testing.T) {
	p := New(secret, "http://x", "http://s", "")
	res, err := p.Refund(context.Background(), payment.RefundRequest{RefundKey: "refund-7", Amount: 5000})
	if err != nil || res.Status != payment.RefundSucceeded || res.Reference != "DMYREF-refund-7" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestDummyNotifyFailures(t *testing.T) {
	p := New(secret, "http://x", "http://localhost:4321", "http://127.0.0.1:1")
	if p.Name() != "dummy" {
		t.Errorf("nama %q", p.Name())
	}
	ok := url.Values{"status": {"paid"}, "amount": {"1"}}
	if rec := postNotify(p, ok); rec.Code != http.StatusBadGateway {
		t.Errorf("webhook tidak terjangkau: %d, want 502", rec.Code)
	}
	req := httptest.NewRequest("POST", "/PAY-abc/notify", strings.NewReader("%zz"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	p.Handler().ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Errorf("form rusak: %d, want 400", rec.Code)
	}
	p.PostURL = ":"
	if rec := postNotify(p, ok); rec.Code != 500 {
		t.Errorf("alamat webhook salah: %d, want 500", rec.Code)
	}
}

func TestDummySignedButInvalidBody(t *testing.T) {
	p := New(secret, "http://x", "", "")
	for _, body := range []string{`bukan json`, `{"reference":"","status":"paid","amount":1}`, `{"reference":"A","status":"refunded","amount":1}`, `{"reference":"A","status":"paid","amount":-1}`} {
		if n, err := p.ParseNotification(notifyReq(t, body, p.sign([]byte(body)))); err == nil {
			t.Errorf("%s harus ditolak: %+v", body, n)
		}
	}
	if dest, ok := p.safeReturn("http://localhost:4321/"); ok {
		t.Errorf("tanpa StoreURL tidak boleh ada pengalihan: %s", dest)
	}
	if s := formatRupiah(-1500); s != "-Rp1.500" {
		t.Errorf("rupiah negatif: %q", s)
	}
}
