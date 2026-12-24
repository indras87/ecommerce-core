package midtrans

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ecommerce-core/backend/internal/payment"
)

const key = "server-key-uji"

// fake meniru Midtrans: mencatat request terakhir dan membalas dengan jawaban yang disiapkan.
type fake struct {
	path, user, reply string
	status            int
	body              map[string]any
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.path = r.Method + " " + r.URL.Path
	f.user, _, _ = r.BasicAuth()
	f.body = nil
	b, _ := io.ReadAll(r.Body)
	_ = json.Unmarshal(b, &f.body)
	w.WriteHeader(f.status)
	_, _ = io.WriteString(w, f.reply)
}

func setup(t *testing.T) (*Provider, *fake) {
	t.Helper()
	f := &fake{status: 200}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	p := New(key, false)
	p.SnapURL, p.APIURL = srv.URL, srv.URL
	p.Now = func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("WIB", 7*3600)) }
	return p, f
}

func TestCreatePayment(t *testing.T) {
	p, f := setup(t)
	f.status, f.reply = 201, `{"token":"tok-1","redirect_url":"https://app.sandbox.midtrans.com/snap/v4/redirection/tok-1"}`
	req := payment.CreateRequest{
		Reference: "PAY-1", Amount: 220600, ExpiresAt: p.Now().Add(29*time.Minute + 50*time.Second), ReturnURL: "http://toko/orders/1/result",
		Customer: payment.Customer{Name: "Budi", Email: "b@x.id", Phone: "0812"},
		Items:    []payment.Item{{Name: strings.Repeat("é", 60), Price: 119000, Quantity: 2}},
	}
	got, err := p.CreatePayment(context.Background(), req)
	if err != nil || got.ProviderRef != "tok-1" || !strings.HasSuffix(got.RedirectURL, "/tok-1") {
		t.Fatalf("%+v %v", got, err)
	}
	if f.path != "POST /snap/v1/transactions" || f.user != key {
		t.Fatalf("request: %q user %q", f.path, f.user)
	}
	b, _ := json.Marshal(f.body)
	for _, want := range []string{`"order_id":"PAY-1"`, `"gross_amount":220600`, `"finish":"http://toko/orders/1/result"`,
		`"start_time":"2026-01-02 03:04:05 +0700"`, `"duration":29`, `"unit":"minutes"`, `"price":-17400`, `"name":"` + strings.Repeat("é", 50) + `"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("body tidak memuat %s: %s", want, b)
		}
	}

	f.status, f.reply = 400, `{"error_messages":["Access denied"]}`
	if _, err := p.CreatePayment(context.Background(), req); err == nil || !strings.Contains(err.Error(), "Access denied") || strings.Contains(err.Error(), key) {
		t.Fatalf("penolakan harus error tanpa membocorkan kunci: %v", err)
	}
	f.status, f.reply = 401, `{"error":"Unauthorized"}`
	if _, err := p.CreatePayment(context.Background(), req); !errors.Is(err, errUnauthorized) {
		t.Fatalf("kunci salah: %v", err)
	}
}

func TestSnapItemsSamaDenganTotal(t *testing.T) {
	items := []payment.Item{{Name: "A", Price: 100000, Quantity: 2}, {Name: "B", Price: 5000, Quantity: 1}}
	for _, total := range []int64{205000, 230000, 180000} {
		var sum int64
		got := snapItems(items, total)
		for _, it := range got {
			sum += it.Price * int64(it.Quantity)
		}
		if sum != total || (total == 205000) != (len(got) == 2) {
			t.Errorf("total %d: %+v", total, got)
		}
	}
}

func notification(p *Provider, status, fraud, extra string) string {
	tr := transaction{OrderID: "PAY-1", StatusCode: "200", GrossAmount: "154600.00"}
	return fmt.Sprintf(`{"order_id":"PAY-1","status_code":"200","gross_amount":"154600.00","signature_key":%q,"transaction_status":%q,"fraud_status":%q%s}`, p.signature(tr), status, fraud, extra)
}

func parse(p *Provider, body string) (payment.Notification, error) {
	return p.ParseNotification(httptest.NewRequest("POST", "/webhooks/payments/midtrans", strings.NewReader(body)))
}

func TestParseNotificationStatus(t *testing.T) {
	p, _ := setup(t)
	for _, c := range []struct{ status, fraud, want string }{
		{"capture", "accept", "paid"}, {"capture", "challenge", "pending"}, {"capture", "deny", "failed"},
		{"settlement", "", "paid"}, {"settlement", "accept", "paid"}, {"pending", "", "pending"}, {"authorize", "accept", "pending"},
		{"deny", "accept", "pending"}, {"cancel", "", "failed"}, {"failure", "", "failed"}, {"expire", "", "expired"},
	} {
		body := notification(p, c.status, c.fraud, "")
		for range 2 { // notifikasi ganda harus memberi hasil yang sama
			n, err := parse(p, body)
			if err != nil || n.Kind != payment.KindPayment || n.Status != c.want || n.Reference != "PAY-1" || n.Amount != 154600 {
				t.Errorf("%s/%s: %+v %v", c.status, c.fraud, n, err)
			}
		}
	}
	if _, err := parse(p, notification(p, "aneh", "", "")); err == nil || errors.Is(err, payment.ErrInvalidSignature) {
		t.Errorf("status tak dikenal harus error biasa: %v", err)
	}
}

func TestMetodeUntukStruk(t *testing.T) {
	p, _ := setup(t)
	for extra, want := range map[string]string{
		`,"payment_type":"qris"`: "QRIS",
		`,"payment_type":"bank_transfer","va_numbers":[{"bank":"bca","va_number":"1"}]`: "BCA Virtual Account",
		`,"payment_type":"bank_transfer","permata_va_number":"1"`:                       "Permata Virtual Account",
		`,"payment_type":"echannel"`:                                                    "Mandiri Virtual Account",
		`,"payment_type":"cstore","store":"alfamart"`:                                   "Alfamart",
		`,"payment_type":"bank_transfer"`:                                               "Virtual Account",
		`,"payment_type":"cstore"`:                                                      "Gerai",
		`,"payment_type":"metode_baru"`:                                                 "metode baru",
		"":                                                                              "",
	} {
		if n, err := parse(p, notification(p, "settlement", "", extra)); err != nil || n.Method != want {
			t.Errorf("%s: %q %v, harus %q", extra, n.Method, err, want)
		}
	}
}

func TestParseNotificationSignature(t *testing.T) {
	p, _ := setup(t)
	good := notification(p, "settlement", "", "")
	for name, body := range map[string]string{
		"jumlah diubah": strings.Replace(good, "154600.00", "1.00", 1),
		"kunci lain":    notification(New("kunci-lain", false), "settlement", "", ""),
		"tanpa tanda":   `{"order_id":"PAY-1","status_code":"200","gross_amount":"154600.00","transaction_status":"settlement"}`,
	} {
		if _, err := parse(p, body); !errors.Is(err, payment.ErrInvalidSignature) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestParseNotificationRefund(t *testing.T) {
	p, _ := setup(t)
	n, err := parse(p, notification(p, "partial_refund", "accept", `,"refunds":[{"refund_key":"refund-1","refund_amount":"1000.00"},{"refund_key":"refund-2","refund_amount":"5000.00"}]`))
	if err != nil || n.Kind != payment.KindRefund || n.Status != payment.RefundSucceeded || n.RefundRef != "refund-2" || n.Amount != 5000 {
		t.Fatalf("%+v %v", n, err)
	}
	if _, err := parse(p, notification(p, "refund", "", "")); err == nil {
		t.Fatal("refund tanpa rincian harus error")
	}
}

func TestCheckStatus(t *testing.T) {
	p, f := setup(t)
	f.reply = `{"order_id":"PAY-1","status_code":"200","gross_amount":"154600.00","transaction_status":"settlement"}`
	n, err := p.CheckStatus(context.Background(), "PAY-1")
	if err != nil || n.Status != "paid" || n.Amount != 154600 || f.path != "GET /v2/PAY-1/status" || f.user != key {
		t.Fatalf("%+v %v %s", n, err, f.path)
	}
	f.reply = `{"status_code":"404","status_message":"Transaction doesn't exist."}`
	if n, err := p.CheckStatus(context.Background(), "PAY-1"); err != nil || n.Status != "pending" {
		t.Fatalf("belum ada transaksi: %+v %v", n, err)
	}
	f.status, f.reply = 401, `{"status_code":"401","status_message":"Unauthorized"}`
	if _, err := p.CheckStatus(context.Background(), "PAY-1"); err == nil {
		t.Fatal("401 harus error")
	}
	f.status, f.reply = 200, `{"order_id":"PAY-2","status_code":"200","gross_amount":"1.00","transaction_status":"settlement"}`
	if _, err := p.CheckStatus(context.Background(), "PAY-1"); err == nil {
		t.Fatal("order_id berbeda harus error")
	}
}

func TestRefund(t *testing.T) {
	p, f := setup(t)
	req := payment.RefundRequest{Reference: "PAY-1", RefundKey: "refund-7", Amount: 5000, Reason: "Rusak"}
	for _, c := range []struct {
		http  int
		reply string
		want  string // kosong = error
	}{
		{200, `{"status_code":"200","transaction_status":"partial_refund"}`, "succeeded"},
		{406, `{"status_code":"406","status_message":"Duplicate refund ID"}`, "pending"},
		{500, `{"status_code":"500"}`, "pending"},
		{502, `<html>`, "pending"},
		{401, `{"error":"Unauthorized"}`, ""},
		{200, `{"status_code":"412","status_message":"Merchant cannot modify the status of the transaction"}`, ""},
		{200, `{"status_code":"414","status_message":"invalid amount"}`, ""},
	} {
		f.status, f.reply = c.http, c.reply
		res, err := p.Refund(context.Background(), req)
		if (err != nil) != (c.want == "") || (err == nil && (res.Status != c.want || res.Reference != "refund-7")) {
			t.Errorf("%d %s: %+v %v", c.http, c.reply, res, err)
		}
	}
	if f.path != "POST /v2/PAY-1/refund" || f.body["refund_key"] != "refund-7" || f.body["amount"] != float64(5000) {
		t.Fatalf("request: %s %v", f.path, f.body)
	}
}

func TestLingkungan(t *testing.T) {
	if p := New(key, true); p.SnapURL != "https://app.midtrans.com" || p.APIURL != "https://api.midtrans.com" {
		t.Fatalf("produksi: %+v", p.SnapURL)
	}
	if p := New(key, false); !strings.Contains(p.SnapURL, "sandbox") || !strings.Contains(p.APIURL, "sandbox") {
		t.Fatal("default harus sandbox")
	}
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, errors.New("koneksi putus") }

func TestParseNotificationUnreadable(t *testing.T) {
	p, _ := setup(t)
	if p.Name() != "midtrans" {
		t.Errorf("nama %q", p.Name())
	}
	signed := func(order, amount string) string {
		sig := p.signature(transaction{OrderID: order, StatusCode: "200", GrossAmount: amount})
		return fmt.Sprintf(`{"order_id":%q,"status_code":"200","gross_amount":%q,"signature_key":%q,"transaction_status":"settlement"}`, order, amount, sig)
	}
	for name, body := range map[string]string{
		"bukan JSON":     `<html>`,
		"tanpa order_id": signed("", "1000.00"),
		"jumlah huruf":   signed("PAY-1", "abc"),
		"jumlah minus":   signed("PAY-1", "-5"),
		"ada sen":        signed("PAY-1", "1000.50"),
		"refund rusak":   notification(p, "refund", "", `,"refunds":[{"refund_key":"r","refund_amount":"x"}]`),
	} {
		if n, err := parse(p, body); err == nil {
			t.Errorf("%s harus ditolak: %+v", name, n)
		}
	}
	if _, err := p.ParseNotification(httptest.NewRequest("POST", "/", brokenBody{})); err == nil {
		t.Error("body terputus harus error")
	}
}

func TestCheckStatusUnusual(t *testing.T) {
	p, f := setup(t)
	f.reply = `{"order_id":"PAY-1","status_code":"200","gross_amount":"1000.00","transaction_status":"partial_refund"}`
	if n, err := p.CheckStatus(context.Background(), "PAY-1"); err != nil || n.Status != "paid" || n.Kind != payment.KindPayment {
		t.Errorf("order yang sudah direfund tetap terhitung lunas: %+v %v", n, err)
	}
	for name, reply := range map[string]string{"gangguan": `{"status_code":"500","status_message":"error"}`, "bukan JSON": `<html>`, "bentuk lain": `[]`} {
		f.reply = reply
		if n, err := p.CheckStatus(context.Background(), "PAY-1"); err == nil {
			t.Errorf("%s harus error: %+v", name, n)
		}
	}
	p.APIURL = "http://127.0.0.1:1"
	if _, err := p.CheckStatus(context.Background(), "PAY-1"); err == nil {
		t.Error("Midtrans tidak terjangkau harus error")
	}
	// Tidak jelas apakah permintaan sampai: refund tidak boleh dianggap gagal, nanti uang kembali dua kali.
	if res, err := p.Refund(context.Background(), payment.RefundRequest{Reference: "PAY-1", RefundKey: "refund-1"}); err != nil || res.Status != "pending" {
		t.Errorf("refund saat jaringan putus: %+v %v", res, err)
	}
}

func TestRefundWithoutStatusCode(t *testing.T) {
	p, f := setup(t)
	f.reply = `{}` // kode HTTP dipakai bila body tidak menyebut status_code
	if res, err := p.Refund(context.Background(), payment.RefundRequest{Reference: "PAY-1", RefundKey: "refund-1"}); err != nil || res.Status != "succeeded" {
		t.Errorf("%+v %v", res, err)
	}
}
