package httpapi

import (
	"errors"
	"net/http"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/order"
)

type userOrdersHandler struct{ orders *order.Service }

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
	WriteJSON(w, http.StatusOK, ps)
}
