package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/mail"
)

// Restock mengirim kabar "tersedia lagi". Dipilih pekerjaan berkala karena stok bisa kembali lewat banyak
// jalan (penyesuaian, retur, refund, pesanan kedaluwarsa).
type Restock struct {
	Pool     *pgxpool.Pool
	Mailer   mail.Mailer
	StoreURL string
	Clock    func() time.Time
}

// RunOnce mengirim kabar untuk semua permintaan yang variannya sudah berstok dan mengembalikan jumlahnya.
func (j *Restock) RunOnce(ctx context.Context) (int, error) {
	sent := 0
	for {
		rows, err := gen.New(j.Pool).ClaimRestockAlerts(ctx, pgtype.Timestamptz{Time: j.Clock(), Valid: true})
		if err != nil {
			return sent, err
		}
		for _, a := range rows {
			var images map[string]string
			_ = json.Unmarshal(a.Images, &images) // tanpa gambar, email tetap terkirim
			first, _, _ := strings.Cut(strings.TrimSpace(a.Name), " ")
			mail.SendBestEffort(ctx, j.Mailer, mail.BackInStock(a.Email, first, a.ProductName, strings.ToUpper(a.Size),
				images[a.Color], fmt.Sprintf("%s/products/%d", j.StoreURL, a.ProductID)))
		}
		sent += len(rows)
		if len(rows) < batchSize {
			return sent, nil
		}
	}
}

// Start menjalankan RunOnce tiap interval sampai ctx dibatalkan. Error hanya di-log.
func (j *Restock) Start(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := j.RunOnce(ctx); err != nil && ctx.Err() == nil {
				slog.Error("kirim kabar stok gagal", "error", err)
			}
		}
	}
}
