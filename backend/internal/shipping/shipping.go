// Package shipping mendefinisikan interface provider pengiriman dan tipe pendukungnya.
// Implementasi nyata ada di sub-package dan hanya dipilih di cmd/api.
package shipping

import (
	"context"
	"errors"
	"net/http"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusShipped   Status = "shipped"
	StatusInTransit Status = "in_transit"
	StatusDelivered Status = "delivered"
	StatusFailed    Status = "failed"
)

var (
	// ErrInvalidSignature dikembalikan ParseNotification jika tanda tangan webhook tidak cocok.
	ErrInvalidSignature = errors.New("shipping: tanda tangan notifikasi tidak valid")
	// ErrNoNextStatus dikembalikan Simulator jika tidak ada status berikutnya.
	ErrNoNextStatus = errors.New("shipping: tidak ada status berikutnya")
)

// Rank dipakai untuk menolak status mundur. Status tak dikenal bernilai -1.
func Rank(s Status) int {
	switch s {
	case StatusPending:
		return 0
	case StatusShipped:
		return 1
	case StatusInTransit:
		return 2
	case StatusDelivered:
		return 3
	case StatusFailed:
		return 4
	}
	return -1
}

type Origin struct{ City, PostalCode string }

type Item struct {
	Name                  string
	Value                 int64
	WeightGrams, Quantity int
}

type RateRequest struct {
	Origin      Origin
	Destination Address
	WeightGrams int
	Items       []Item
}

type Rate struct {
	Courier, Service string
	Price            int64
	EstimatedDays    string
}

type ShipmentRequest struct {
	Reference        string // mis. "ORDER-123"
	Origin           Origin
	Destination      Address
	Courier, Service string
	Items            []Item
}

type Shipment struct {
	TrackingNumber, ProviderRef string
	Status                      Status
}

type Notification struct {
	TrackingNumber, ProviderRef string
	Status                      Status
	Raw                         []byte
}

type Provider interface {
	Name() string
	Rates(ctx context.Context, req RateRequest) ([]Rate, error)
	CreateShipment(ctx context.Context, req ShipmentRequest) (Shipment, error)
	// ParseNotification memverifikasi tanda tangan dan mem-parse request webhook.
	ParseNotification(r *http.Request) (Notification, error)
}

// Simulator hanya diimplementasikan provider dummy.
type Simulator interface {
	SimulateNext(ctx context.Context, trackingNumber string, current Status) (Status, error)
}
