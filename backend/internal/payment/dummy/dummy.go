// Package dummy adalah provider pembayaran lokal dengan halaman bayar. Hanya cmd/api yang boleh mengimpornya.
package dummy

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ecommerce-core/backend/internal/payment"
)

const signatureHeader = "X-Dummy-Signature"

type Provider struct {
	Secret        string
	PostURL       string // URL webhook backend sendiri, tujuan notifikasi dari halaman dummy
	PublicBaseURL string
	StoreURL      string
	Client        *http.Client
}

var _ payment.Provider = (*Provider)(nil)

func New(secret, publicBaseURL, storeURL, postURL string) *Provider {
	return &Provider{
		Secret: secret, PublicBaseURL: strings.TrimRight(publicBaseURL, "/"), StoreURL: storeURL, PostURL: postURL,
		Client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (p *Provider) Name() string { return "dummy" }

func (p *Provider) CreatePayment(_ context.Context, req payment.CreateRequest) (payment.Payment, error) {
	u := p.PublicBaseURL + "/dummy/payments/" + url.PathEscape(req.Reference) +
		"?amount=" + strconv.FormatInt(req.Amount, 10) + "&return=" + url.QueryEscape(req.ReturnURL)
	if !req.ExpiresAt.IsZero() {
		u += "&expires=" + url.QueryEscape(req.ExpiresAt.UTC().Format(time.RFC3339))
	}
	return payment.Payment{ProviderRef: "DMYPAY-" + req.Reference, RedirectURL: u, ExpiresAt: req.ExpiresAt}, nil
}

func (p *Provider) sign(body []byte) string {
	m := hmac.New(sha256.New, []byte(p.Secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

type payload struct {
	Reference string `json:"reference"`
	Status    string `json:"status"`
	Amount    int64  `json:"amount"`
	Method    string `json:"method,omitempty"`
}

func validStatus(s string) bool {
	return s == payment.StatusPaid || s == payment.StatusFailed || s == payment.StatusExpired
}

// ParseNotification membaca body satu kali, memverifikasi HMAC, lalu mem-parse JSON.
func (p *Provider) ParseNotification(r *http.Request) (payment.Notification, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return payment.Notification{}, err
	}
	got, err := hex.DecodeString(r.Header.Get(signatureHeader))
	want, _ := hex.DecodeString(p.sign(body))
	if err != nil || !hmac.Equal(got, want) {
		return payment.Notification{}, payment.ErrInvalidSignature
	}
	var pl payload
	if err := json.Unmarshal(body, &pl); err != nil {
		return payment.Notification{}, fmt.Errorf("payment dummy: body tidak valid: %w", err)
	}
	if pl.Reference == "" || !validStatus(pl.Status) || pl.Amount < 0 {
		return payment.Notification{}, fmt.Errorf("payment dummy: reference, status atau amount tidak valid")
	}
	return payment.Notification{Kind: payment.KindPayment, Reference: pl.Reference, Status: pl.Status, Amount: pl.Amount, Method: pl.Method, Raw: body}, nil
}

// Refund selalu langsung berhasil.
func (p *Provider) Refund(_ context.Context, req payment.RefundRequest) (payment.RefundResult, error) {
	return payment.RefundResult{Reference: "DMYREF-" + req.RefundKey, Status: payment.RefundSucceeded}, nil
}
