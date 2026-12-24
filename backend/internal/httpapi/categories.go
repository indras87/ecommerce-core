package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
)

type categoryHandler struct{ svc *catalog.Service }

type categoryJSON struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
	// SizeGuide kosong bila kategori belum punya panduan ukuran.
	SizeGuide string `json:"sizeGuide"`
}

func toCategoryJSON(c gen.Category) categoryJSON {
	return categoryJSON{c.ID, c.Name, c.Slug, c.SizeGuide}
}

// categoryError mengubah error service menjadi APIError; error lain tetap 500.
func categoryError(err error) error {
	var ve *catalog.ValidationError
	switch {
	case errors.As(err, &ve):
		return ErrValidation(ve.Field, ve.Message)
	case errors.Is(err, catalog.ErrSlugTaken):
		return ErrConflict("slug_taken", "Slug sudah dipakai")
	case errors.Is(err, catalog.ErrCategoryInUse):
		return ErrConflict("category_in_use", "Kategori masih dipakai produk")
	case errors.Is(err, catalog.ErrNotFound):
		return ErrNotFound("Kategori tidak ditemukan")
	}
	return err
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		return 0, ErrNotFound("Data tidak ditemukan")
	}
	return id, nil
}

func (h *categoryHandler) list(w http.ResponseWriter, r *http.Request) {
	rows, err := h.svc.ListCategories(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	items := make([]categoryJSON, len(rows))
	for i, c := range rows {
		items[i] = toCategoryJSON(c)
	}
	WriteJSON(w, http.StatusOK, NewPage(items, int64(len(items))))
}

func (h *categoryHandler) decode(w http.ResponseWriter, r *http.Request) (catalog.CategoryInput, error) {
	var body struct {
		Name, Slug string
		SizeGuide  *string
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		return catalog.CategoryInput{}, err
	}
	return catalog.CategoryInput{Name: body.Name, Slug: body.Slug, SizeGuide: body.SizeGuide}, nil
}

func (h *categoryHandler) create(w http.ResponseWriter, r *http.Request) {
	in, err := h.decode(w, r)
	if err != nil {
		WriteError(w, err)
		return
	}
	c, err := h.svc.CreateCategory(r.Context(), in)
	if err != nil {
		WriteError(w, categoryError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, toCategoryJSON(c))
}

func (h *categoryHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	in, err := h.decode(w, r)
	if err != nil {
		WriteError(w, err)
		return
	}
	c, err := h.svc.UpdateCategory(r.Context(), id, in)
	if err != nil {
		WriteError(w, categoryError(err))
		return
	}
	WriteJSON(w, http.StatusOK, toCategoryJSON(c))
}

func (h *categoryHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := h.svc.DeleteCategory(r.Context(), id); err != nil {
		WriteError(w, categoryError(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
