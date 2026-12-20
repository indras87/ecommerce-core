package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/shipping"
)

// shippingWebhook menerima notifikasi status pengiriman. Tanda tangan diverifikasi oleh provider sebelum
// isi notifikasi dipercaya. Duplikat dan status mundur dibalas 200 agar provider berhenti mengirim ulang.
func shippingWebhook(orders *order.Service, prov shipping.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, err := prov.ParseNotification(r)
		if errors.Is(err, shipping.ErrInvalidSignature) {
			WriteError(w, &APIError{http.StatusUnauthorized, "invalid_signature", "Tanda tangan tidak valid", nil})
			return
		}
		if err != nil {
			slog.Warn("notifikasi pengiriman tidak dapat dibaca", "error", err)
			WriteError(w, ErrBadRequest("invalid_notification", "Notifikasi tidak valid"))
			return
		}
		_, err = orders.ApplyShipping(r.Context(), prov.Name(), n)
		switch {
		case err == nil:
			WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		case errors.Is(err, order.ErrShipmentNotFound):
			WriteError(w, ErrNotFound("Pengiriman tidak ditemukan"))
		case errors.Is(err, order.ErrInvalidShippingNotification):
			WriteError(w, ErrBadRequest("invalid_notification", "Status notifikasi tidak valid"))
		default:
			WriteError(w, err)
		}
	}
}
