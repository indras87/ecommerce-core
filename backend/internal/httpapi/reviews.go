package httpapi

import (
	"errors"
	"net/http"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/review"
)

type reviewHandler struct{ svc *review.Service }

func reviewError(err error) error {
	var ie *order.InputError
	switch {
	case errors.As(err, &ie):
		return ErrBadRequest(ie.Code, ie.Message)
	case errors.Is(err, review.ErrOrderNotFound):
		return ErrNotFound("Order tidak ditemukan")
	case errors.Is(err, review.ErrNotFound):
		return ErrNotFound("Data tidak ditemukan")
	case errors.Is(err, review.ErrNotDelivered):
		return ErrConflict("order_not_reviewable", "Ulasan hanya untuk pesanan yang sudah diterima")
	case errors.Is(err, review.ErrProductGone):
		return ErrConflict("product_gone", "Produk ini sudah tidak dijual, jadi tidak bisa diulas")
	case errors.Is(err, review.ErrInvalidPhotoURL):
		return ErrUnprocessable("invalid_photo_url", "URL foto harus berasal dari Cloudinary toko ini")
	}
	return err
}

// filteredPage membaca limit, offset, dan filter.
func filteredPage(r *http.Request, valid func(string) bool) (limit, offset int, filter string, err error) {
	if limit, offset, err = ParsePage(r); err != nil {
		return
	}
	if filter = r.URL.Query().Get("filter"); !valid(filter) {
		err = ErrValidation("filter", "tidak dikenal")
	}
	return
}

func (h *reviewHandler) list(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	limit, offset, filter, err := filteredPage(r, review.ValidFilter)
	if err != nil {
		WriteError(w, err)
		return
	}
	items, total, err := h.svc.List(r.Context(), id, filter, limit, offset)
	if err != nil {
		WriteError(w, reviewError(err))
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *reviewHandler) submit(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var body struct {
		Items []review.Item `json:"items"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	if err := h.svc.Submit(r.Context(), p.UserID, id, body.Items); err != nil {
		WriteError(w, reviewError(err))
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"orderId": id, "saved": len(body.Items)})
}

func (h *reviewHandler) listAdmin(w http.ResponseWriter, r *http.Request) {
	limit, offset, filter, err := filteredPage(r, review.ValidAdminFilter)
	if err != nil {
		WriteError(w, err)
		return
	}
	items, total, err := h.svc.ListAdmin(r.Context(), filter, limit, offset)
	if err != nil {
		WriteError(w, reviewError(err))
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *reviewHandler) getAdmin(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	d, err := h.svc.AdminGet(r.Context(), id)
	if err != nil {
		WriteError(w, reviewError(err))
		return
	}
	WriteJSON(w, http.StatusOK, d)
}

func (h *reviewHandler) reply(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var body struct {
		Reply string `json:"reply"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	if err := h.svc.Reply(r.Context(), id, body.Reply); err != nil {
		WriteError(w, reviewError(err))
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (h *reviewHandler) setHidden(hidden bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			WriteError(w, err)
			return
		}
		if err := h.svc.SetHidden(r.Context(), id, hidden); err != nil {
			WriteError(w, reviewError(err))
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{"id": id, "hidden": hidden})
	}
}
