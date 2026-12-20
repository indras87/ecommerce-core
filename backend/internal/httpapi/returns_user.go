package httpapi

import (
	"errors"
	"net/http"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/refund"
	"ecommerce-core/backend/internal/returns"
)

type returnsUserHandler struct{ svc *returns.Service }

// returnsError memetakan error layanan retur ke respons API; error lain menjadi 500.
func returnsError(err error) error {
	var ie *order.InputError
	switch {
	case errors.As(err, &ie):
		return ErrBadRequest(ie.Code, ie.Message)
	case errors.Is(err, returns.ErrNotFound):
		return ErrNotFound("Retur atau order tidak ditemukan")
	case errors.Is(err, returns.ErrOrderNotReturnable):
		return ErrConflict("order_not_returnable", "Retur hanya bisa diajukan untuk order yang sudah diterima")
	case errors.Is(err, returns.ErrWindowClosed):
		return ErrConflict("return_window_closed", "Batas waktu pengajuan retur sudah lewat")
	case errors.Is(err, returns.ErrAlreadyActive):
		return ErrConflict("return_already_active", "Order ini masih punya retur yang sedang diproses")
	case errors.Is(err, returns.ErrQuantityExceeds):
		return ErrUnprocessable("return_quantity_exceeds", "Jumlah retur melebihi jumlah yang dibeli")
	case errors.Is(err, returns.ErrInvalidPhotoURL):
		return ErrUnprocessable("invalid_photo_url", "URL foto harus berasal dari Cloudinary toko ini")
	case errors.Is(err, returns.ErrInvalidState):
		return ErrConflict("invalid_return_state", "Status retur tidak mengizinkan aksi ini")
	case errors.Is(err, returns.ErrDecisionsIncomplete):
		return ErrUnprocessable("decisions_incomplete", "Keputusan restock harus mencakup semua item retur tepat sekali")
	case errors.Is(err, returns.ErrRestockExceeds), errors.Is(err, refund.ErrRestockExceeds):
		return ErrUnprocessable("restock_exceeds", "Jumlah restock melebihi jumlah yang bisa dikembalikan")
	case errors.Is(err, returns.ErrRefundExceeds), errors.Is(err, refund.ErrExceedsRemaining):
		return ErrUnprocessable("refund_exceeds_remaining", "Jumlah refund melebihi sisa yang bisa direfund")
	case errors.Is(err, returns.ErrRefundExists), errors.Is(err, refund.ErrReturnRefundExists):
		return ErrConflict("return_refund_exists", "Retur ini sudah punya refund")
	}
	return err
}

func (h *returnsUserHandler) submit(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var body struct {
		Items []struct {
			OrderItemID int64 `json:"orderItemId"`
			Quantity    int   `json:"quantity"`
		} `json:"items"`
		Reason      string   `json:"reason"`
		Description string   `json:"description"`
		PhotoURLs   []string `json:"photoUrls"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	in := returns.SubmitInput{Reason: body.Reason, Description: body.Description, PhotoURLs: body.PhotoURLs}
	for _, it := range body.Items {
		in.Items = append(in.Items, returns.SubmitItem{OrderItemID: it.OrderItemID, Quantity: it.Quantity})
	}
	p, _ := auth.FromContext(r.Context())
	returnID, err := h.svc.Submit(r.Context(), p.UserID, id, in)
	if err != nil {
		WriteError(w, returnsError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, map[string]any{"id": returnID, "orderId": id, "status": returns.StatusRequested})
}

func (h *returnsUserHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	items, total, err := h.svc.ListByUser(r.Context(), p.UserID, limit, offset)
	if err != nil {
		WriteError(w, returnsError(err))
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *returnsUserHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	d, err := h.svc.Get(r.Context(), p.UserID, id)
	if err != nil {
		WriteError(w, returnsError(err))
		return
	}
	WriteJSON(w, http.StatusOK, d)
}

func (h *returnsUserHandler) cancel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	if err := h.svc.Cancel(r.Context(), p.UserID, id); err != nil {
		WriteError(w, returnsError(err))
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"id": id, "status": returns.StatusCancelled})
}

func (h *returnsUserHandler) shipBack(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var body struct {
		Courier        string `json:"courier"`
		TrackingNumber string `json:"trackingNumber"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	if err := h.svc.ShipBack(r.Context(), p.UserID, id, body.Courier, body.TrackingNumber); err != nil {
		WriteError(w, returnsError(err))
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"id": id, "status": returns.StatusShippedBack})
}
