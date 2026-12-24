package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db/gen"
)

// Sale adalah promo persen satu produk, berlaku pada [StartsAt, EndsAt). Harganya dihitung sale_price di database.
type Sale struct {
	Percent  int       `json:"percent"`
	StartsAt time.Time `json:"startsAt"`
	EndsAt   time.Time `json:"endsAt"`
}

// parseSale: tidak dikirim = promo dibiarkan (set false); null = promo dihapus; objek = promo diganti.
func parseSale(raw json.RawMessage) (set bool, sale *Sale, err error) {
	if len(raw) == 0 {
		return false, nil, nil
	}
	if string(bytes.TrimSpace(raw)) == "null" {
		return true, nil, nil
	}
	var s Sale
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	switch {
	case dec.Decode(&s) != nil:
		return false, nil, &ValidationError{"sale", "format tidak valid"}
	case s.Percent < 1 || s.Percent > 90:
		return false, nil, &ValidationError{"sale", "persen harus 1 sampai 90"}
	case s.StartsAt.IsZero() || s.EndsAt.IsZero():
		return false, nil, &ValidationError{"sale", "waktu mulai dan selesai wajib diisi"}
	case !s.EndsAt.After(s.StartsAt):
		return false, nil, &ValidationError{"sale", "waktu selesai harus sesudah mulai"}
	}
	return true, &s, nil
}

func saveSale(ctx context.Context, q *gen.Queries, productID int64, raw json.RawMessage) error {
	set, s, err := parseSale(raw)
	if err != nil || !set {
		return err
	}
	p := gen.SetProductSaleParams{ID: productID}
	if s != nil {
		p.Percent = pgtype.Int2{Int16: int16(s.Percent), Valid: true}
		p.StartsAt = pgtype.Timestamptz{Time: s.StartsAt, Valid: true}
		p.EndsAt = pgtype.Timestamptz{Time: s.EndsAt, Valid: true}
	}
	return q.SetProductSale(ctx, p)
}

func saleOf(percent pgtype.Int2, starts, ends pgtype.Timestamptz) *Sale {
	if !percent.Valid {
		return nil
	}
	return &Sale{Percent: int(percent.Int16), StartsAt: starts.Time.UTC(), EndsAt: ends.Time.UTC()}
}

// Active melaporkan apakah promo berlaku pada waktu at.
func (s *Sale) Active(at time.Time) bool {
	return s != nil && !at.Before(s.StartsAt) && at.Before(s.EndsAt)
}
