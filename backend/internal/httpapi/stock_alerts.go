package httpapi

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/db/gen"
)

const maxWaitingAlerts = 20

// addStockAlert mencatat permintaan "kabari saya" untuk varian yang habis. Aman diulang.
func addStockAlert(q *gen.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			VariantID int64 `json:"variantId"`
		}
		if err := DecodeJSON(w, r, &body); err != nil {
			WriteError(w, err)
			return
		}
		p, _ := auth.FromContext(r.Context())
		if p.Email == "" {
			WriteError(w, ErrBadRequest("email_required", "Akun Anda belum punya email"))
			return
		}
		stock, err := q.GetVariantStock(r.Context(), body.VariantID)
		if errors.Is(err, pgx.ErrNoRows) {
			WriteError(w, ErrNotFound("Varian tidak ditemukan"))
			return
		}
		if err != nil {
			WriteError(w, err)
			return
		}
		if stock > 0 {
			WriteError(w, ErrConflict("in_stock", "Stok masih tersedia"))
			return
		}
		n, err := q.CountWaitingAlerts(r.Context(), gen.CountWaitingAlertsParams{UserID: p.UserID, ExceptVariantID: body.VariantID})
		if err != nil {
			WriteError(w, err)
			return
		}
		if n >= maxWaitingAlerts {
			WriteError(w, ErrConflict("too_many_alerts", "Paling banyak 20 barang yang ditunggu"))
			return
		}
		if err := q.AddStockAlert(r.Context(), gen.AddStockAlertParams{VariantID: body.VariantID, UserID: p.UserID, Email: p.Email, Name: p.Name}); err != nil {
			WriteError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
