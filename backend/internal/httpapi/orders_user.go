package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
)

type userOrdersHandler struct {
	orders   *order.Service
	provider payment.Provider
}

func userOrderError(err error) error {
	if errors.Is(err, order.ErrOrderNotFound) {
		return ErrNotFound("Order tidak ditemukan")
	}
	return err
}

func (h *userOrdersHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	items, total, err := h.orders.ListUserOrders(r.Context(), p.UserID, limit, offset)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *userOrdersHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	v, err := h.orders.UserOrderView(r.Context(), p.UserID, id)
	if err != nil {
		WriteError(w, userOrderError(err))
		return
	}
	WriteJSON(w, http.StatusOK, v)
}

func (h *userOrdersHandler) payment(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	ps, err := h.orders.UserPaymentStatus(r.Context(), p.UserID, id)
	if err != nil {
		WriteError(w, userOrderError(err))
		return
	}
	if h.syncPayment(r.Context(), ps) {
		if ps, err = h.orders.UserPaymentStatus(r.Context(), p.UserID, id); err != nil {
			WriteError(w, userOrderError(err))
			return
		}
	}
	WriteJSON(w, http.StatusOK, ps)
}

// syncPayment menanyakan pembayaran yang masih menunggu langsung ke provider, untuk webhook yang terlambat
// atau tidak sampai (misalnya di localhost). Kegagalan hanya dicatat: webhook tetap jalur utama.
func (h *userOrdersHandler) syncPayment(ctx context.Context, ps *order.PaymentStatus) bool {
	checker, ok := h.provider.(payment.StatusChecker)
	if !ok || ps.Status != payment.StatusPending || ps.Provider != h.provider.Name() {
		return false
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	n, err := checker.CheckStatus(cctx, ps.Reference)
	if err == nil && n.Status == payment.StatusPending {
		return false
	}
	if err == nil {
		// Konteks request bisa batal saat pelanggan menutup halaman; status yang sudah diketahui tetap disimpan.
		_, err = h.orders.ApplyPayment(context.WithoutCancel(ctx), h.provider.Name(), n)
	}
	if err != nil {
		slog.Warn("cek status pembayaran gagal", "orderId", ps.OrderID, "error", err)
		return false
	}
	return true
}
