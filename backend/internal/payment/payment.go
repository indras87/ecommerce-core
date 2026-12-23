// Package payment mendefinisikan interface provider pembayaran dan tipe pendukungnya.
// Implementasi nyata ada di sub-package dan hanya dipilih di cmd/api.
package payment

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// Status pembayaran internal (tabel payments.status).
const (
	StatusPending           = "pending"
	StatusPaid              = "paid"
	StatusFailed            = "failed"
	StatusExpired           = "expired"
	StatusPartiallyRefunded = "partially_refunded"
	StatusRefunded          = "refunded"
)

// Status refund (tabel refunds.status).
const (
	RefundPending   = "pending"
	RefundSucceeded = "succeeded"
	RefundFailed    = "failed"
)

// ErrInvalidSignature dikembalikan ParseNotification jika tanda tangan webhook tidak cocok.
var ErrInvalidSignature = errors.New("payment: tanda tangan notifikasi tidak valid")

// Rank dipakai untuk menolak status mundur (PLAN.md bagian 6.2). Status tak dikenal bernilai -1.
func Rank(status string) int {
	switch status {
	case StatusPending:
		return 0
	case StatusPaid, StatusFailed, StatusExpired:
		return 1
	case StatusPartiallyRefunded:
		return 2
	case StatusRefunded:
		return 3
	}
	return -1
}

type CreateRequest struct {
	Reference string // referensi unik kita; dipakai provider sebagai order_id / external_id
	Amount    int64
	ExpiresAt time.Time
	ReturnURL string
	Customer  Customer
	Items     []Item
}

type Customer struct{ Name, Email, Phone string }

type Item struct {
	Name     string
	Price    int64
	Quantity int
}

type Payment struct {
	ProviderRef, RedirectURL string
	ExpiresAt                time.Time
}

type Kind string

const (
	KindPayment Kind = "payment"
	KindRefund  Kind = "refund"
)

type Notification struct {
	Kind      Kind
	Reference string // referensi pembayaran kita
	Status    string // status internal pembayaran, atau status refund untuk KindRefund
	RefundRef string // diisi untuk KindRefund
	Amount    int64
	Method    string // nama metode untuk struk, mis. "BCA Virtual Account"; boleh kosong
	Raw       []byte
}

type RefundRequest struct {
	Reference, ProviderRef string
	RefundKey              string // idempoten: "refund-<id>", stabil untuk retry
	Amount                 int64
	Reason                 string
}

type RefundResult struct {
	Reference string
	Status    string // pending|succeeded|failed
}

type Provider interface {
	Name() string
	CreatePayment(ctx context.Context, req CreateRequest) (Payment, error)
	// ParseNotification memverifikasi tanda tangan dan mem-parse request webhook.
	ParseNotification(r *http.Request) (Notification, error)
	// Refund mengembalikan error hanya jika permintaan pasti tidak diterima provider.
	// Hasil yang belum pasti harus dikembalikan sebagai Status "pending".
	Refund(ctx context.Context, req RefundRequest) (RefundResult, error)
}

// StatusChecker opsional: provider yang bisa ditanya status pembayarannya langsung. Dipakai saat pelanggan
// kembali ke store, supaya pesanan tetap terkonfirmasi walau webhook terlambat atau tidak sampai.
type StatusChecker interface {
	CheckStatus(ctx context.Context, reference string) (Notification, error)
}
