package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
)

// paymentWebhook menerima notifikasi pembayaran dari provider. Tanda tangan diverifikasi oleh provider
// sebelum isi notifikasi dipercaya. Duplikat dan status mundur dibalas 200 agar provider berhenti mengirim ulang.
func paymentWebhook(orders *order.Service, prov payment.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, err := prov.ParseNotification(r)
		if errors.Is(err, payment.ErrInvalidSignature) {
			WriteError(w, &APIError{http.StatusUnauthorized, "invalid_signature", "Tanda tangan tidak valid", nil})
			return
		}
		if err != nil {
			slog.Warn("notifikasi pembayaran tidak dapat dibaca", "error", err)
			WriteError(w, ErrBadRequest("invalid_notification", "Notifikasi tidak valid"))
			return
		}
		if n.Kind == payment.KindRefund {
			// Notifikasi refund ditangani di modul refund (T39).
			WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		}
		_, err = orders.ApplyPayment(r.Context(), prov.Name(), n)
		switch {
		case err == nil:
			WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		case errors.Is(err, order.ErrPaymentNotFound):
			WriteError(w, ErrNotFound("Pembayaran tidak ditemukan"))
		case errors.Is(err, order.ErrAmountMismatch):
			slog.Error("jumlah notifikasi pembayaran tidak cocok", "reference", n.Reference, "amount", n.Amount)
			WriteError(w, ErrBadRequest("amount_mismatch", "Jumlah pembayaran tidak sesuai"))
		case errors.Is(err, order.ErrInvalidNotification):
			WriteError(w, ErrBadRequest("invalid_notification", "Status notifikasi tidak valid"))
		default:
			WriteError(w, err)
		}
	}
}
