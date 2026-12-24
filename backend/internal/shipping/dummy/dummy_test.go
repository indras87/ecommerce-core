package dummy

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/shipping"
)

func TestRatesRoundUpKg(t *testing.T) {
	p := New("s", "")
	for _, c := range []struct {
		grams        int
		reg, express int64
	}{
		{1, 15000, 28000}, {1000, 15000, 28000}, {1001, 20000, 36000}, {0, 15000, 28000},
	} {
		rates, err := p.Rates(context.Background(), shipping.RateRequest{WeightGrams: c.grams})
		if err != nil || len(rates) != 2 {
			t.Fatalf("%d g: %v %v", c.grams, rates, err)
		}
		if rates[0] != (shipping.Rate{Courier: "DUMMY", Service: "REG", Price: c.reg, EstimatedDays: "2-3"}) ||
			rates[1] != (shipping.Rate{Courier: "DUMMY", Service: "EXPRESS", Price: c.express, EstimatedDays: "1"}) {
			t.Errorf("%d g: %+v", c.grams, rates)
		}
	}
}

func TestCreateShipmentTrackingFormat(t *testing.T) {
	p := New("s", "")
	re := regexp.MustCompile(`^DMY\d{10}$`)
	seen := map[string]bool{}
	for range 20 {
		s, err := p.CreateShipment(context.Background(), shipping.ShipmentRequest{})
		if err != nil || !re.MatchString(s.TrackingNumber) || s.ProviderRef != s.TrackingNumber || s.Status != shipping.StatusShipped {
			t.Fatalf("%+v %v", s, err)
		}
		seen[s.TrackingNumber] = true
	}
	if len(seen) < 2 {
		t.Fatal("resi harus acak")
	}
}

func signedRequest(p *Provider, body, sig string) *http.Request {
	r := httptest.NewRequest("POST", "/webhooks/shipping/dummy", strings.NewReader(body))
	if sig == "" {
		sig = p.sign([]byte(body))
	}
	r.Header.Set(signatureHeader, sig)
	return r
}

func TestNotificationSignature(t *testing.T) {
	p := New("rahasia", "")
	body := `{"trackingNumber":"DMY0123456789","status":"in_transit"}`

	n, err := p.ParseNotification(signedRequest(p, body, ""))
	if err != nil || n.TrackingNumber != "DMY0123456789" || n.Status != shipping.StatusInTransit || string(n.Raw) != body {
		t.Fatalf("valid: %+v %v", n, err)
	}

	valid := p.sign([]byte(body))
	for name, r := range map[string]*http.Request{
		"tanda tangan salah": signedRequest(p, body, strings.Repeat("0", 64)),
		"bukan hex":          signedRequest(p, body, "zzzz"),
		"body diubah":        signedRequest(p, strings.Replace(body, "in_transit", "delivered", 1), valid),
		"secret lain":        signedRequest(New("lain", ""), body, ""),
		"tanpa header":       httptest.NewRequest("POST", "/", strings.NewReader(body)),
	} {
		if _, err := p.ParseNotification(r); !errors.Is(err, shipping.ErrInvalidSignature) {
			t.Errorf("%s: want ErrInvalidSignature, got %v", name, err)
		}
	}

	for name, b := range map[string]string{
		"status tak dikenal": `{"trackingNumber":"DMY1","status":"lost"}`,
		"tanpa resi":         `{"status":"delivered"}`,
		"bukan json":         `nope`,
	} {
		if _, err := p.ParseNotification(signedRequest(p, b, "")); err == nil || errors.Is(err, shipping.ErrInvalidSignature) {
			t.Errorf("%s: want error parse, got %v", name, err)
		}
	}
}

func TestSimulateNext(t *testing.T) {
	var bodies []string
	var sigs []string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		sigs = append(sigs, r.Header.Get(signatureHeader))
		w.WriteHeader(status)
	}))
	defer srv.Close()
	p := New("rahasia", srv.URL)
	ctx := context.Background()

	cur := shipping.StatusShipped
	for _, want := range []shipping.Status{shipping.StatusInTransit, shipping.StatusDelivered} {
		got, err := p.SimulateNext(ctx, "DMY0123456789", cur)
		if err != nil || got != want {
			t.Fatalf("dari %s: %s %v", cur, got, err)
		}
		cur = got
	}
	if len(bodies) != 2 {
		t.Fatalf("webhook dipanggil %d kali", len(bodies))
	}
	for i, want := range []shipping.Status{shipping.StatusInTransit, shipping.StatusDelivered} {
		n, err := p.ParseNotification(signedRequest(p, bodies[i], sigs[i]))
		if err != nil || n.TrackingNumber != "DMY0123456789" || n.Status != want {
			t.Errorf("body %d: %+v %v", i, n, err)
		}
	}

	for _, s := range []shipping.Status{shipping.StatusDelivered, shipping.StatusPending, shipping.StatusFailed} {
		if _, err := p.SimulateNext(ctx, "DMY1", s); !errors.Is(err, shipping.ErrNoNextStatus) {
			t.Errorf("%s: want ErrNoNextStatus, got %v", s, err)
		}
	}
	if len(bodies) != 2 {
		t.Error("tanpa status berikutnya tidak boleh memanggil webhook")
	}

	status = http.StatusBadRequest
	if _, err := p.SimulateNext(ctx, "DMY1", shipping.StatusShipped); err == nil {
		t.Error("balasan non-2xx harus error")
	}
}

func TestSimulateNextFailures(t *testing.T) {
	for name, postURL := range map[string]string{"alamat rusak": ":", "webhook tidak hidup": "http://127.0.0.1:1"} {
		p := New("rahasia-uji", postURL)
		if _, err := p.SimulateNext(context.Background(), "TRK1", shipping.StatusShipped); err == nil {
			t.Errorf("%s: harus error", name)
		}
	}
}
