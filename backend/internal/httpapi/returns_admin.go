package httpapi

import (
	"net/http"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/returns"
)

type returnsAdminHandler struct{ svc *returns.Service }

func (h *returnsAdminHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	status, err := QueryText(r, "status")
	if err != nil {
		WriteError(w, err)
		return
	}
	if status != "" && !returns.ValidStatus(status) {
		WriteError(w, ErrValidation("status", "tidak dikenal"))
		return
	}
	items, total, err := h.svc.ListAdmin(r.Context(), status, limit, offset)
	if err != nil {
		WriteError(w, returnsError(err))
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *returnsAdminHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	d, err := h.svc.AdminGet(r.Context(), id)
	if err != nil {
		WriteError(w, returnsError(err))
		return
	}
	WriteJSON(w, http.StatusOK, d)
}

// review menjalankan approve atau reject; body {"note": "..."}.
func (h *returnsAdminHandler) review(fn func(s *returns.Service, r *http.Request, id int64, note, adminID string) error, status string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			WriteError(w, err)
			return
		}
		var body struct {
			Note string `json:"note"`
		}
		if r.ContentLength != 0 { // note opsional pada approve: body kosong diperbolehkan
			if err := DecodeJSON(w, r, &body); err != nil {
				WriteError(w, err)
				return
			}
		}
		p, _ := auth.FromContext(r.Context())
		if err := fn(h.svc, r, id, body.Note, p.UserID); err != nil {
			WriteError(w, returnsError(err))
			return
		}
		WriteJSON(w, http.StatusOK, map[string]any{"id": id, "status": status})
	}
}

func (h *returnsAdminHandler) approve() http.HandlerFunc {
	return h.review(func(s *returns.Service, r *http.Request, id int64, note, adminID string) error {
		return s.Approve(r.Context(), id, note, adminID)
	}, returns.StatusApproved)
}

func (h *returnsAdminHandler) reject() http.HandlerFunc {
	return h.review(func(s *returns.Service, r *http.Request, id int64, note, adminID string) error {
		return s.Reject(r.Context(), id, note, adminID)
	}, returns.StatusRejected)
}

func (h *returnsAdminHandler) receive(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var body struct {
		Items []struct {
			ReturnItemID int64 `json:"returnItemId"`
			Restock      bool  `json:"restock"`
		} `json:"items"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	decisions := make([]returns.Decision, len(body.Items))
	for i, it := range body.Items {
		decisions[i] = returns.Decision{ReturnItemID: it.ReturnItemID, Restock: it.Restock}
	}
	p, _ := auth.FromContext(r.Context())
	if err := h.svc.Receive(r.Context(), id, decisions, p.UserID); err != nil {
		WriteError(w, returnsError(err))
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"id": id, "status": returns.StatusReceived})
}

func (h *returnsAdminHandler) refund(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var body struct {
		Amount *int64 `json:"amount"`
		Reason string `json:"reason"`
	}
	if r.ContentLength != 0 { // amount dan reason opsional: body kosong diperbolehkan
		if err := DecodeJSON(w, r, &body); err != nil {
			WriteError(w, err)
			return
		}
	}
	p, _ := auth.FromContext(r.Context())
	res, err := h.svc.RefundReturn(r.Context(), id, body.Amount, body.Reason, p.UserID)
	if err != nil {
		WriteError(w, returnsError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, res)
}
