// Package dummy adalah provider pengiriman lokal. Hanya cmd/api yang boleh mengimpornya.
package dummy

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"time"

	"ecommerce-core/backend/internal/shipping"
)

const signatureHeader = "X-Dummy-Signature"

type Provider struct {
	Secret  string
	Client  *http.Client
	PostURL string // URL webhook backend sendiri, tujuan SimulateNext
}

var (
	_ shipping.Provider  = (*Provider)(nil)
	_ shipping.Simulator = (*Provider)(nil)
)

func New(secret, postURL string) *Provider {
	return &Provider{Secret: secret, PostURL: postURL, Client: &http.Client{Timeout: 10 * time.Second}}
}

func (p *Provider) Name() string { return "dummy" }

func (p *Provider) Rates(_ context.Context, req shipping.RateRequest) ([]shipping.Rate, error) {
	kg := int64((req.WeightGrams + 999) / 1000)
	if kg < 1 {
		kg = 1
	}
	return []shipping.Rate{
		{Courier: "DUMMY", Service: "REG", Price: 10000 + 5000*kg, EstimatedDays: "2-3"},
		{Courier: "DUMMY", Service: "EXPRESS", Price: 20000 + 8000*kg, EstimatedDays: "1"},
	}, nil
}

func (p *Provider) CreateShipment(_ context.Context, _ shipping.ShipmentRequest) (shipping.Shipment, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(10_000_000_000))
	if err != nil {
		return shipping.Shipment{}, err
	}
	resi := fmt.Sprintf("DMY%010d", n.Int64())
	return shipping.Shipment{TrackingNumber: resi, ProviderRef: resi, Status: shipping.StatusShipped}, nil
}

func (p *Provider) sign(body []byte) string {
	m := hmac.New(sha256.New, []byte(p.Secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

type payload struct {
	TrackingNumber string          `json:"trackingNumber"`
	Status         shipping.Status `json:"status"`
}

// ParseNotification membaca body satu kali, memverifikasi HMAC, lalu mem-parse JSON.
func (p *Provider) ParseNotification(r *http.Request) (shipping.Notification, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return shipping.Notification{}, err
	}
	got, err := hex.DecodeString(r.Header.Get(signatureHeader))
	want, _ := hex.DecodeString(p.sign(body))
	if err != nil || !hmac.Equal(got, want) {
		return shipping.Notification{}, shipping.ErrInvalidSignature
	}
	var pl payload
	if err := json.Unmarshal(body, &pl); err != nil {
		return shipping.Notification{}, fmt.Errorf("shipping dummy: body tidak valid: %w", err)
	}
	if pl.TrackingNumber == "" || shipping.Rank(pl.Status) < 0 {
		return shipping.Notification{}, fmt.Errorf("shipping dummy: trackingNumber atau status tidak valid")
	}
	return shipping.Notification{TrackingNumber: pl.TrackingNumber, ProviderRef: pl.TrackingNumber, Status: pl.Status, Raw: body}, nil
}

// SimulateNext mengirim notifikasi bertanda tangan untuk status berikutnya ke PostURL.
func (p *Provider) SimulateNext(ctx context.Context, trackingNumber string, current shipping.Status) (shipping.Status, error) {
	var next shipping.Status
	switch current {
	case shipping.StatusShipped:
		next = shipping.StatusInTransit
	case shipping.StatusInTransit:
		next = shipping.StatusDelivered
	default:
		return "", shipping.ErrNoNextStatus
	}
	body, err := json.Marshal(payload{TrackingNumber: trackingNumber, Status: next})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.PostURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(signatureHeader, p.sign(body))
	resp, err := p.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("shipping dummy: webhook membalas %d", resp.StatusCode)
	}
	return next, nil
}
