package httpapi

import (
	"errors"
	"net/http"
	"time"

	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/voucher"
)

type voucherAdminHandler struct{ q *gen.Queries }

type voucherAdminJSON struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code"`
	Type         string    `json:"type"`
	Value        int64     `json:"value"`
	MaxDiscount  *int64    `json:"maxDiscount"`
	MinSubtotal  int64     `json:"minSubtotal"`
	StartsAt     time.Time `json:"startsAt"`
	EndsAt       time.Time `json:"endsAt"`
	UsageLimit   *int64    `json:"usageLimit"`
	PerUserLimit *int64    `json:"perUserLimit"`
	IsActive     bool      `json:"isActive"`
	UsedCount    int64     `json:"usedCount"`
	CreatedAt    time.Time `json:"createdAt"`
}

func toVoucherAdminJSON(a voucher.Admin) voucherAdminJSON {
	return voucherAdminJSON{
		ID: a.ID, Code: a.Code, Type: a.Type, Value: a.Value, MaxDiscount: a.MaxDiscount, MinSubtotal: a.MinSubtotal,
		StartsAt: a.StartsAt.UTC(), EndsAt: a.EndsAt.UTC(), UsageLimit: a.UsageLimit, PerUserLimit: a.PerUserLimit,
		IsActive: a.IsActive, UsedCount: a.UsedCount, CreatedAt: a.CreatedAt.UTC(),
	}
}

func voucherAdminError(err error) error {
	var ve *voucher.ValidationError
	switch {
	case errors.As(err, &ve):
		return ErrValidation(ve.Field, ve.Message)
	case errors.Is(err, voucher.ErrCodeTaken):
		return ErrConflict("code_taken", "Kode voucher sudah dipakai")
	case errors.Is(err, voucher.ErrInUse):
		return ErrConflict("voucher_in_use", "Voucher sudah pernah dipakai; nonaktifkan saja")
	case errors.Is(err, voucher.ErrIDNotFound):
		return ErrNotFound("Voucher tidak ditemukan")
	}
	return err
}

func (h *voucherAdminHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	rows, total, err := voucher.List(r.Context(), h.q, limit, offset)
	if err != nil {
		WriteError(w, err)
		return
	}
	items := make([]voucherAdminJSON, len(rows))
	for i, a := range rows {
		items[i] = toVoucherAdminJSON(a)
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *voucherAdminHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	a, err := voucher.Get(r.Context(), h.q, id)
	if err != nil {
		WriteError(w, voucherAdminError(err))
		return
	}
	WriteJSON(w, http.StatusOK, toVoucherAdminJSON(a))
}

func (h *voucherAdminHandler) create(w http.ResponseWriter, r *http.Request) {
	var in voucher.CreateInput
	if err := DecodeJSON(w, r, &in); err != nil {
		WriteError(w, err)
		return
	}
	a, err := voucher.Create(r.Context(), h.q, in)
	if err != nil {
		WriteError(w, voucherAdminError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, toVoucherAdminJSON(a))
}

func (h *voucherAdminHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in voucher.Input
	if err := DecodeJSON(w, r, &in); err != nil {
		WriteError(w, err)
		return
	}
	a, err := voucher.Update(r.Context(), h.q, id, in)
	if err != nil {
		WriteError(w, voucherAdminError(err))
		return
	}
	WriteJSON(w, http.StatusOK, toVoucherAdminJSON(a))
}

func (h *voucherAdminHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := voucher.Delete(r.Context(), h.q, id); err != nil {
		WriteError(w, voucherAdminError(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
