// Package midtrans adalah provider pembayaran lewat Midtrans Snap: pelanggan memilih metode pembayaran
// (QRIS, virtual account, e-wallet, kartu, gerai) di halaman Midtrans. Hanya cmd/api yang boleh mengimpornya.
package midtrans

import (
	"bytes"
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ecommerce-core/backend/internal/payment"
)

// maxItemName adalah batas panjang nama barang di item_details.
const maxItemName = 50

type Provider struct {
	serverKey string
	SnapURL   string // https://app.sandbox.midtrans.com
	APIURL    string // https://api.sandbox.midtrans.com
	Client    *http.Client
	Now       func() time.Time
}

var (
	_ payment.Provider      = (*Provider)(nil)
	_ payment.StatusChecker = (*Provider)(nil)
)

// New memakai sandbox kecuali production bernilai true. Server key harus dari lingkungan yang sama.
func New(serverKey string, production bool) *Provider {
	p := &Provider{
		serverKey: serverKey, SnapURL: "https://app.sandbox.midtrans.com", APIURL: "https://api.sandbox.midtrans.com",
		Client: &http.Client{Timeout: 15 * time.Second}, Now: time.Now,
	}
	if production {
		p.SnapURL, p.APIURL = "https://app.midtrans.com", "https://api.midtrans.com"
	}
	return p
}

func (p *Provider) Name() string { return "midtrans" }

// errUnauthorized: server key salah, atau kunci sandbox dipakai di produksi dan sebaliknya.
var errUnauthorized = errors.New("midtrans: server key ditolak (HTTP 401); periksa MIDTRANS_SERVER_KEY dan MIDTRANS_PRODUCTION")

// call mengirim request JSON dan membaca jawabannya. Status HTTP selain 2xx bukan error di sini, kecuali 401.
func (p *Provider) call(ctx context.Context, method, endpoint string, in, out any) (int, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return 0, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return 0, err
	}
	req.SetBasicAuth(p.serverKey, "")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return resp.StatusCode, errUnauthorized
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return resp.StatusCode, err
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return resp.StatusCode, fmt.Errorf("midtrans: jawaban HTTP %d bukan JSON: %w", resp.StatusCode, err)
	}
	return resp.StatusCode, nil
}

type snapItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Quantity int    `json:"quantity"`
}

// snapItems menyusun rincian barang. Midtrans menolak transaksi bila jumlahnya tidak sama dengan total,
// jadi ongkir dan potongan ditambahkan sebagai satu baris penyesuaian.
func snapItems(items []payment.Item, total int64) []snapItem {
	out := make([]snapItem, 0, len(items)+1)
	var sum int64
	for i, it := range items {
		name := []rune(it.Name)
		if len(name) > maxItemName {
			name = name[:maxItemName]
		}
		out = append(out, snapItem{ID: strconv.Itoa(i + 1), Name: string(name), Price: it.Price, Quantity: it.Quantity})
		sum += it.Price * int64(it.Quantity)
	}
	if diff := total - sum; diff != 0 {
		out = append(out, snapItem{ID: "penyesuaian", Name: "Ongkir dan potongan", Price: diff, Quantity: 1})
	}
	return out
}

func (p *Provider) CreatePayment(ctx context.Context, req payment.CreateRequest) (payment.Payment, error) {
	in := map[string]any{
		"transaction_details": map[string]any{"order_id": req.Reference, "gross_amount": req.Amount},
		"item_details":        snapItems(req.Items, req.Amount),
		"customer_details":    map[string]any{"first_name": req.Customer.Name, "email": req.Customer.Email, "phone": req.Customer.Phone},
		"credit_card":         map[string]any{"secure": true},
		"callbacks":           map[string]any{"finish": req.ReturnURL},
	}
	// Dibulatkan ke bawah: pembayaran tidak boleh masih terbuka setelah pesanan dibatalkan otomatis.
	if !req.ExpiresAt.IsZero() {
		now := p.Now()
		minutes := max(1, int(req.ExpiresAt.Sub(now)/time.Minute))
		in["expiry"] = map[string]any{"start_time": now.Format("2006-01-02 15:04:05 -0700"), "unit": "minutes", "duration": minutes}
	}
	var out struct {
		Token       string   `json:"token"`
		RedirectURL string   `json:"redirect_url"`
		Errors      []string `json:"error_messages"`
	}
	code, err := p.call(ctx, http.MethodPost, p.SnapURL+"/snap/v1/transactions", in, &out)
	if err != nil {
		return payment.Payment{}, err
	}
	if code != http.StatusCreated || out.RedirectURL == "" {
		return payment.Payment{}, fmt.Errorf("midtrans: transaksi ditolak (HTTP %d): %s", code, strings.Join(out.Errors, "; "))
	}
	return payment.Payment{ProviderRef: out.Token, RedirectURL: out.RedirectURL, ExpiresAt: req.ExpiresAt}, nil
}

type transaction struct {
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	StatusMessage     string `json:"status_message"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	PaymentType       string `json:"payment_type"`
	Store             string `json:"store"`
	PermataVA         string `json:"permata_va_number"`
	VANumbers         []struct {
		Bank string `json:"bank"`
	} `json:"va_numbers"`
	Refunds []struct {
		RefundKey string `json:"refund_key"`
		Amount    string `json:"refund_amount"`
	} `json:"refunds"`
}

func (p *Provider) signature(t transaction) string {
	sum := sha512.Sum512([]byte(t.OrderID + t.StatusCode + t.GrossAmount + p.serverKey))
	return hex.EncodeToString(sum[:])
}

// rupiah mem-parse "154600.00" menjadi 154600. Pecahan selain nol ditolak karena rupiah tidak punya sen.
func rupiah(s string) (int64, error) {
	whole, frac, _ := strings.Cut(s, ".")
	n, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || n < 0 || strings.Trim(frac, "0") != "" {
		return 0, fmt.Errorf("midtrans: jumlah %q tidak valid", s)
	}
	return n, nil
}

// paymentStatus memetakan status transaksi ke status internal.
func paymentStatus(status, fraud string) (string, error) {
	switch status {
	case "capture", "settlement":
		switch fraud {
		case "", "accept":
			return payment.StatusPaid, nil
		case "challenge": // menunggu tinjauan merchant di dashboard
			return payment.StatusPending, nil
		}
		return payment.StatusFailed, nil
	case "pending", "authorize":
		return payment.StatusPending, nil
	case "deny":
		// Di halaman Snap pelanggan masih bisa mencoba lagi dengan metode lain untuk pesanan yang sama.
		// Bila tidak jadi membayar, Midtrans mengirim "expire".
		return payment.StatusPending, nil
	case "cancel", "failure":
		return payment.StatusFailed, nil
	case "expire":
		return payment.StatusExpired, nil
	}
	return "", fmt.Errorf("midtrans: transaction_status %q tidak dikenal", status)
}

// method menulis nama metode untuk struk. Jenis baru dari Midtrans tampil apa adanya.
func (t transaction) method() string {
	switch t.PaymentType {
	case "bank_transfer":
		switch {
		case len(t.VANumbers) > 0:
			return strings.ToUpper(t.VANumbers[0].Bank) + " Virtual Account"
		case t.PermataVA != "":
			return "Permata Virtual Account"
		}
		return "Virtual Account"
	case "echannel":
		return "Mandiri Virtual Account"
	case "cstore":
		if t.Store != "" {
			return strings.ToUpper(t.Store[:1]) + t.Store[1:]
		}
		return "Gerai"
	}
	names := map[string]string{"credit_card": "Kartu kredit atau debit", "qris": "QRIS", "gopay": "GoPay", "shopeepay": "ShopeePay", "dana": "DANA", "ovo": "OVO", "akulaku": "Akulaku", "kredivo": "Kredivo"}
	if name, ok := names[t.PaymentType]; ok {
		return name
	}
	return strings.ReplaceAll(t.PaymentType, "_", " ")
}

func (t transaction) notification(raw []byte) (payment.Notification, error) {
	if t.OrderID == "" {
		return payment.Notification{}, errors.New("midtrans: order_id kosong")
	}
	amount, err := rupiah(t.GrossAmount)
	if err != nil {
		return payment.Notification{}, err
	}
	n := payment.Notification{Kind: payment.KindPayment, Reference: t.OrderID, Amount: amount, Method: t.method(), Raw: raw}
	n.Status, err = paymentStatus(t.TransactionStatus, t.FraudStatus)
	return n, err
}

// ParseNotification memverifikasi signature_key lalu memetakan status. Untuk refund, RefundRef adalah refund_key kita.
func (p *Provider) ParseNotification(r *http.Request) (payment.Notification, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return payment.Notification{}, err
	}
	var t transaction
	if err := json.Unmarshal(raw, &t); err != nil {
		return payment.Notification{}, fmt.Errorf("midtrans: body tidak valid: %w", err)
	}
	if subtle.ConstantTimeCompare([]byte(p.signature(t)), []byte(t.SignatureKey)) != 1 {
		return payment.Notification{}, payment.ErrInvalidSignature
	}
	if t.TransactionStatus != "refund" && t.TransactionStatus != "partial_refund" {
		return t.notification(raw)
	}
	if len(t.Refunds) == 0 {
		return payment.Notification{}, errors.New("midtrans: notifikasi refund tanpa rincian refunds")
	}
	last := t.Refunds[len(t.Refunds)-1] // yang terbaru ada di akhir
	amount, err := rupiah(last.Amount)
	if err != nil {
		return payment.Notification{}, err
	}
	return payment.Notification{Kind: payment.KindRefund, Reference: t.OrderID, Status: payment.RefundSucceeded, RefundRef: last.RefundKey, Amount: amount, Raw: raw}, nil
}

// CheckStatus menanyakan status langsung ke Midtrans. Pelanggan yang belum memilih metode belum punya
// transaksi (404), jadi dianggap masih menunggu.
func (p *Provider) CheckStatus(ctx context.Context, reference string) (payment.Notification, error) {
	pending := payment.Notification{Kind: payment.KindPayment, Reference: reference, Status: payment.StatusPending}
	var raw json.RawMessage
	code, err := p.call(ctx, http.MethodGet, p.APIURL+"/v2/"+url.PathEscape(reference)+"/status", nil, &raw)
	if err != nil {
		return payment.Notification{}, err
	}
	var t transaction
	if err := json.Unmarshal(raw, &t); err != nil {
		return payment.Notification{}, err
	}
	if code == http.StatusNotFound || t.StatusCode == "404" {
		return pending, nil
	}
	if t.TransactionStatus == "" {
		return payment.Notification{}, fmt.Errorf("midtrans: cek status gagal (HTTP %d, %s): %s", code, t.StatusCode, t.StatusMessage)
	}
	if t.OrderID != reference {
		return payment.Notification{}, errors.New("midtrans: order_id pada jawaban status berbeda")
	}
	if t.TransactionStatus == "refund" || t.TransactionStatus == "partial_refund" {
		t.TransactionStatus = "settlement" // hanya bisa direfund bila sudah dibayar
	}
	return t.notification(raw)
}

// Refund meminta pengembalian dana. Virtual account dan gerai ditolak Midtrans (412), jadi admin mentransfer manual.
func (p *Provider) Refund(ctx context.Context, req payment.RefundRequest) (payment.RefundResult, error) {
	pending := payment.RefundResult{Reference: req.RefundKey, Status: payment.RefundPending}
	in := map[string]any{"refund_key": req.RefundKey, "amount": req.Amount, "reason": req.Reason}
	var out transaction
	code, err := p.call(ctx, http.MethodPost, p.APIURL+"/v2/"+url.PathEscape(req.Reference)+"/refund", in, &out)
	if errors.Is(err, errUnauthorized) {
		return payment.RefundResult{}, err
	}
	if err != nil {
		return pending, nil // tidak jelas sampai atau tidak: jangan dianggap gagal
	}
	status := out.StatusCode
	if status == "" {
		status = strconv.Itoa(code)
	}
	switch {
	case status == "200":
		return payment.RefundResult{Reference: req.RefundKey, Status: payment.RefundSucceeded}, nil
	case status == "406", strings.HasPrefix(status, "5"): // kunci refund sudah pernah dipakai, atau gangguan di Midtrans
		return pending, nil
	}
	return payment.RefundResult{}, fmt.Errorf("midtrans: refund ditolak (%s): %s", status, out.StatusMessage)
}
