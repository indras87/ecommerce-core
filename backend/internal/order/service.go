package order

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Service menjalankan operasi order. Clock dan PaymentTTL disuntik agar bisa dites.
type Service struct {
	Pool       *pgxpool.Pool
	Clock      func() time.Time
	PaymentTTL time.Duration
}

// NewService membuat Service; clock nil berarti time.Now.
func NewService(pool *pgxpool.Pool, clock func() time.Time, paymentTTL time.Duration) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{Pool: pool, Clock: clock, PaymentTTL: paymentTTL}
}
