package shipping

import (
	"context"
	"net/http"
	"sync"
)

// Fake adalah Provider untuk test handler: tarif tetap, error bisa disuntik, request terakhir dicatat.
type Fake struct {
	mu       sync.Mutex
	RatesOut []Rate
	Err      error // dikembalikan oleh semua method jika diisi
	lastRate RateRequest
	queue    []Notification
}

var _ Provider = (*Fake)(nil)

func (f *Fake) Name() string { return "fake" }

func (f *Fake) Rates(_ context.Context, req RateRequest) ([]Rate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastRate = req
	if f.Err != nil {
		return nil, f.Err
	}
	if f.RatesOut == nil {
		return []Rate{{Courier: "FAKE", Service: "REG", Price: 15000, EstimatedDays: "2-3"}}, nil
	}
	return f.RatesOut, nil
}

// LastRateRequest mengembalikan request Rates terakhir.
func (f *Fake) LastRateRequest() RateRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastRate
}

func (f *Fake) CreateShipment(_ context.Context, req ShipmentRequest) (Shipment, error) {
	if f.Err != nil {
		return Shipment{}, f.Err
	}
	return Shipment{TrackingNumber: "FAKE-" + req.Reference, ProviderRef: "FAKE-" + req.Reference, Status: StatusShipped}, nil
}

// Enqueue menambahkan notifikasi yang akan dikembalikan ParseNotification berikutnya.
func (f *Fake) Enqueue(n Notification) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queue = append(f.queue, n)
}

// ParseNotification mengambil notifikasi terdepan; antrean kosong dianggap tanda tangan tidak valid.
func (f *Fake) ParseNotification(*http.Request) (Notification, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return Notification{}, f.Err
	}
	if len(f.queue) == 0 {
		return Notification{}, ErrInvalidSignature
	}
	n := f.queue[0]
	f.queue = f.queue[1:]
	return n, nil
}
