package httpapi

import (
	"errors"
	"net/http"

	"ecommerce-core/backend/internal/order"
)

type adminOrdersHandler struct{ orders *order.Service }

func (h *adminOrdersHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	status := r.URL.Query().Get("status")
	if status != "" && !order.ValidStatus(status) {
		WriteError(w, ErrValidation("status", "tidak dikenal"))
		return
	}
	q, err := QueryText(r, "q")
	if err != nil {
		WriteError(w, err)
		return
	}
	items, total, err := h.orders.ListAdminOrders(r.Context(), status, q, limit, offset)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *adminOrdersHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	v, err := h.orders.AdminOrderView(r.Context(), id)
	if errors.Is(err, order.ErrOrderNotFound) {
		WriteError(w, ErrNotFound("Order tidak ditemukan"))
		return
	}
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, v)
}
