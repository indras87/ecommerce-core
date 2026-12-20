package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/shipping"
)

type shipmentAdminHandler struct {
	orders *order.Service
	prov   shipping.Provider
	origin shipping.Origin
	sim    shipping.Simulator
}

func (h *shipmentAdminHandler) create(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	sh, err := h.orders.CreateShipment(r.Context(), id, h.prov, h.origin, p.UserID)
	switch {
	case err == nil:
		WriteJSON(w, http.StatusCreated, sh)
	case errors.Is(err, order.ErrOrderNotFound):
		WriteError(w, ErrNotFound("Order tidak ditemukan"))
	case errors.Is(err, order.ErrInvalidOrderState):
		WriteError(w, ErrConflict("invalid_order_state", "Pengiriman hanya bisa dibuat untuk order yang sudah dibayar"))
	case errors.Is(err, order.ErrShipmentExists):
		WriteError(w, ErrConflict("shipment_exists", "Order ini sudah memiliki pengiriman"))
	case errors.Is(err, order.ErrShippingProvider):
		slog.Error("provider pengiriman gagal membuat pengiriman", "orderId", id, "error", err)
		WriteError(w, &APIError{http.StatusBadGateway, "shipping_provider_error", "Gagal membuat pengiriman di penyedia jasa kirim", nil})
	default:
		WriteError(w, err)
	}
}

// simulateNext hanya didaftarkan saat provider dummy aktif. Simulator mengirim notifikasi bertanda tangan
// ke webhook backend sendiri, sehingga status berubah lewat jalur yang sama dengan provider sungguhan.
func (h *shipmentAdminHandler) simulateNext(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	sh, err := h.orders.ShipmentOf(r.Context(), id)
	if errors.Is(err, order.ErrShipmentNotFound) {
		WriteError(w, ErrNotFound("Pengiriman tidak ditemukan"))
		return
	}
	if err != nil {
		WriteError(w, err)
		return
	}
	// Shipment delivered dibiarkan sampai simulator: jawabannya no_next_status. Selain itu order harus masih shipped,
	// kalau tidak notifikasi akan diabaikan webhook dan simulasi tampak berhasil padahal tidak mengubah apa pun.
	if sh.Status != string(shipping.StatusDelivered) && sh.OrderStatus != string(order.Shipped) {
		WriteError(w, ErrConflict("invalid_order_state", "Simulasi hanya bisa dijalankan untuk order yang sedang dikirim"))
		return
	}
	next, err := h.sim.SimulateNext(r.Context(), sh.TrackingNumber, shipping.Status(sh.Status))
	switch {
	case err == nil:
		WriteJSON(w, http.StatusOK, map[string]string{"status": string(next)})
	case errors.Is(err, shipping.ErrNoNextStatus):
		WriteError(w, ErrConflict("no_next_status", "Tidak ada status berikutnya untuk pengiriman ini"))
	default:
		slog.Error("simulasi pengiriman gagal", "orderId", id, "error", err)
		WriteError(w, &APIError{http.StatusBadGateway, "shipping_provider_error", "Simulasi pengiriman gagal", nil})
	}
}
