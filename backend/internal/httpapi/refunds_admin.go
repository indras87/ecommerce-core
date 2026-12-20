package httpapi

import (
	"errors"
	"net/http"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/refund"
)

type refundAdminHandler struct{ refunds *refund.Service }

// refundError memetakan error layanan refund ke respons API; error lain menjadi 500.
func refundError(err error) error {
	var ie *order.InputError
	switch {
	case errors.As(err, &ie):
		return ErrBadRequest(ie.Code, ie.Message)
	case errors.Is(err, refund.ErrOrderNotFound):
		return ErrNotFound("Order tidak ditemukan")
	case errors.Is(err, refund.ErrInvalidOrderState):
		return ErrConflict("invalid_order_state", "Status order tidak mengizinkan refund")
	case errors.Is(err, refund.ErrExceedsRemaining):
		return ErrUnprocessable("refund_exceeds_remaining", "Jumlah refund melebihi sisa yang bisa direfund")
	case errors.Is(err, refund.ErrRestockExceeds):
		return ErrUnprocessable("restock_exceeds", "Jumlah restock melebihi jumlah yang bisa dikembalikan")
	}
	return err
}

func (h *refundAdminHandler) create(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var body struct {
		Amount       int64  `json:"amount"`
		Reason       string `json:"reason"`
		RestockItems []struct {
			OrderItemID int64 `json:"orderItemId"`
			Quantity    int   `json:"quantity"`
		} `json:"restockItems"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	in := refund.CreateInput{OrderID: id, Amount: body.Amount, Reason: body.Reason, AdminUserID: p.UserID}
	for _, it := range body.RestockItems {
		in.Restock = append(in.Restock, refund.RestockItem{OrderItemID: it.OrderItemID, Quantity: it.Quantity})
	}
	res, err := h.refunds.Create(r.Context(), in)
	if err != nil {
		WriteError(w, refundError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, res)
}

func (h *refundAdminHandler) cancel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	res, err := h.refunds.CancelAndRefund(r.Context(), id, body.Reason, p.UserID)
	if err != nil {
		WriteError(w, refundError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, res)
}
