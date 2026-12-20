package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/refund"
)

// paymentWebhook menerima notifikasi pembayaran dari provider. Tanda tangan diverifikasi oleh provider
// sebelum isi notifikasi dipercaya. Duplikat dan status mundur dibalas 200 agar provider berhenti mengirim ulang.
func paymentWebhook(orders *order.Service, refunds *refund.Service, prov payment.Provider) http.HandlerFunc {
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
			finalizeRefund(w, r, refunds, prov.Name(), n)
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

// finalizeRefund menyelesaikan refund yang menunggu notifikasi provider. Finalize idempotent, jadi
// notifikasi ganda dibalas 200.
func finalizeRefund(w http.ResponseWriter, r *http.Request, refunds *refund.Service, provider string, n payment.Notification) {
	if refunds == nil {
		WriteError(w, ErrNotFound("Refund tidak ditemukan"))
		return
	}
	id, err := refunds.FindByProviderRef(r.Context(), provider, n.RefundRef)
	if err == nil {
		err = refunds.Finalize(r.Context(), id, n.Status)
	}
	switch {
	case err == nil:
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	case errors.Is(err, refund.ErrRefundNotFound):
		WriteError(w, ErrNotFound("Refund tidak ditemukan"))
	case errors.Is(err, refund.ErrInvalidStatus):
		WriteError(w, ErrBadRequest("invalid_notification", "Status notifikasi tidak valid"))
	default:
		WriteError(w, err)
	}
}
