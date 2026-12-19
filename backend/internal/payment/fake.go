package payment

import (
	"context"
	"net/http"
	"sync"
)

// Fake adalah Provider untuk test domain dan handler. CreateFn/RefundFn menggantikan perilaku default;
// notifikasi yang diantrekan dengan Enqueue dikembalikan satu per satu oleh ParseNotification.
type Fake struct {
	CreateFn func(ctx context.Context, req CreateRequest) (Payment, error)
	RefundFn func(ctx context.Context, req RefundRequest) (RefundResult, error)

	mu      sync.Mutex
	queue   []Notification
	creates []CreateRequest
	refunds []RefundRequest
}

var _ Provider = (*Fake)(nil)

func (f *Fake) Name() string { return "fake" }

func (f *Fake) CreatePayment(ctx context.Context, req CreateRequest) (Payment, error) {
	f.mu.Lock()
	f.creates = append(f.creates, req)
	fn := f.CreateFn
	f.mu.Unlock()
	if fn != nil {
		return fn(ctx, req)
	}
	return Payment{ProviderRef: "FAKE-" + req.Reference, RedirectURL: "https://pay.example/" + req.Reference, ExpiresAt: req.ExpiresAt}, nil
}

func (f *Fake) Refund(ctx context.Context, req RefundRequest) (RefundResult, error) {
	f.mu.Lock()
	f.refunds = append(f.refunds, req)
	fn := f.RefundFn
	f.mu.Unlock()
	if fn != nil {
		return fn(ctx, req)
	}
	return RefundResult{Reference: "FAKEREF-" + req.RefundKey, Status: RefundSucceeded}, nil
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
	if len(f.queue) == 0 {
		return Notification{}, ErrInvalidSignature
	}
	n := f.queue[0]
	f.queue = f.queue[1:]
	return n, nil
}

// CreateCalls mengembalikan salinan semua CreateRequest yang diterima.
func (f *Fake) CreateCalls() []CreateRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]CreateRequest(nil), f.creates...)
}

// RefundCalls mengembalikan salinan semua RefundRequest yang diterima.
func (f *Fake) RefundCalls() []RefundRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]RefundRequest(nil), f.refunds...)
}
