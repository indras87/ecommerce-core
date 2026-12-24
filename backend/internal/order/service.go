package order

import (
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/shipping"
)

// Service menjalankan operasi order. Clock dan PaymentTTL disuntik agar bisa dites.
type Service struct {
	Pool       *pgxpool.Pool
	Clock      func() time.Time
	PaymentTTL time.Duration
	// Shipping dan Origin dipakai Checkout untuk menghitung ulang ongkir di server; diisi oleh wiring.
	Shipping shipping.Provider
	Origin   shipping.Origin
	// Mailer mengirim email setelah commit (best-effort); nil berarti tidak ada email.
	Mailer mail.Mailer
	// ReturnWindowDays adalah batas hari pengajuan retur sejak delivered_at.
	ReturnWindowDays int
	// StoreURL adalah alamat store untuk tautan di email pengiriman dan ajakan ulasan.
	StoreURL string

	// shipInflight berisi id order yang pengirimannya sedang dibuat (lihat CreateShipment).
	shipInflight sync.Map
}

// NewService membuat Service; clock nil berarti time.Now.
func NewService(pool *pgxpool.Pool, clock func() time.Time, paymentTTL time.Duration) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{Pool: pool, Clock: clock, PaymentTTL: paymentTTL, ReturnWindowDays: 7}
}
