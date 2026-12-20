// Package jobs berisi pekerjaan latar yang berjalan di dalam proses API.
package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/order"
)

// batchSize harus sama dengan LIMIT di query ListExpiredPendingOrders.
const batchSize = 50

// Expirer membatalkan order pending_payment yang pembayarannya sudah lewat expires_at.
type Expirer struct {
	Pool   *pgxpool.Pool
	Orders *order.Service
	Clock  func() time.Time
}

// RunOnce membatalkan semua order kedaluwarsa dan mengembalikan jumlah yang benar-benar dibatalkan.
// Pemilihan memakai SKIP LOCKED agar order yang sedang diproses webhook atau job lain dilewati; pembatalan
// sendiri lewat CancelUnpaid (lock order → payment → varian, sama seperti webhook) yang idempotent,
// jadi pemanggilan ganda tidak mengembalikan stok dua kali.
func (e *Expirer) RunOnce(ctx context.Context) (int, error) {
	cancelled := 0
	for {
		var ids []int64
		err := db.WithTx(ctx, e.Pool, func(tx pgx.Tx) error {
			var err error
			ids, err = gen.New(tx).ListExpiredPendingOrders(ctx, pgtype.Timestamptz{Time: e.Clock(), Valid: true})
			return err
		})
		if err != nil {
			return cancelled, err
		}
		for _, id := range ids {
			ok, err := e.Orders.CancelUnpaid(ctx, id, "expired", "payment_expired")
			if err != nil {
				return cancelled, err
			}
			if ok {
				cancelled++
			}
		}
		if len(ids) < batchSize {
			return cancelled, nil
		}
	}
}

// Start menjalankan RunOnce tiap interval sampai ctx dibatalkan. Error hanya di-log.
func (e *Expirer) Start(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n, err := e.RunOnce(ctx)
			if err != nil && ctx.Err() == nil {
				slog.Error("job kedaluwarsa order gagal", "error", err)
			}
			if n > 0 {
				slog.Info("order kedaluwarsa dibatalkan", "count", n)
			}
		}
	}
}
