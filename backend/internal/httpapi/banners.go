package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"ecommerce-core/backend/internal/banner"
	"ecommerce-core/backend/internal/db/gen"
)

type bannerHandler struct{ q *gen.Queries }

type bannerProductJSON struct {
	ID       int64           `json:"id"`
	Name     string          `json:"name"`
	Images   json.RawMessage `json:"images"`
	MinPrice int64           `json:"minPrice"`
	MaxPrice int64           `json:"maxPrice"`
}

type bannerJSON struct {
	ID           int64              `json:"id"`
	Slot         string             `json:"slot"`
	Heading      string             `json:"heading"`
	Label        string             `json:"label"`
	Title        string             `json:"title"`
	Body         string             `json:"body"`
	ImageURL     string             `json:"imageUrl"`
	Image2URL    string             `json:"image2Url"`
	ImageAlt     string             `json:"imageAlt"`
	ButtonLabel  string             `json:"buttonLabel"`
	LinkURL      string             `json:"linkUrl"`
	Button2Label string             `json:"button2Label"`
	Link2URL     string             `json:"link2Url"`
	Product      *bannerProductJSON `json:"product"`
	SortOrder    int32              `json:"sortOrder"`
	IsActive     bool               `json:"isActive"`
}

func toBannerJSON(r gen.ListBannersRow) bannerJSON {
	b := r.Banner
	out := bannerJSON{
		ID: b.ID, Slot: b.Slot, Heading: b.Heading, Label: b.Label, Title: b.Title, Body: b.Body, ImageURL: b.ImageUrl,
		Image2URL: b.Image2Url, ImageAlt: b.ImageAlt, ButtonLabel: b.ButtonLabel, LinkURL: b.LinkUrl,
		Button2Label: b.Button2Label, Link2URL: b.Link2Url, SortOrder: b.SortOrder, IsActive: b.IsActive,
	}
	if b.ProductID.Valid {
		out.Product = &bannerProductJSON{ID: b.ProductID.Int64, Name: r.ProductName, Images: r.ProductImages, MinPrice: r.MinPrice, MaxPrice: r.MaxPrice}
	}
	return out
}

func bannerError(err error) error {
	var ve *banner.ValidationError
	switch {
	case errors.As(err, &ve):
		return ErrValidation(ve.Field, ve.Message)
	case errors.Is(err, banner.ErrNotFound):
		return ErrNotFound("Banner tidak ditemukan")
	}
	return err
}

// list melayani daftar publik (hanya aktif) dan daftar admin (semua).
func (h *bannerHandler) list(onlyActive bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := banner.List(r.Context(), h.q, onlyActive)
		if err != nil {
			WriteError(w, err)
			return
		}
		items := make([]bannerJSON, len(rows))
		for i, row := range rows {
			items[i] = toBannerJSON(row)
		}
		WriteJSON(w, http.StatusOK, NewPage(items, int64(len(items))))
	}
}

func (h *bannerHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	row, err := banner.Get(r.Context(), h.q, id)
	if err != nil {
		WriteError(w, bannerError(err))
		return
	}
	WriteJSON(w, http.StatusOK, toBannerJSON(row))
}

func (h *bannerHandler) create(w http.ResponseWriter, r *http.Request) {
	var in banner.Input
	if err := DecodeJSON(w, r, &in); err != nil {
		WriteError(w, err)
		return
	}
	row, err := banner.Create(r.Context(), h.q, in)
	if err != nil {
		WriteError(w, bannerError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, toBannerJSON(row))
}

func (h *bannerHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in banner.Input
	if err := DecodeJSON(w, r, &in); err != nil {
		WriteError(w, err)
		return
	}
	row, err := banner.Update(r.Context(), h.q, id, in)
	if err != nil {
		WriteError(w, bannerError(err))
		return
	}
	WriteJSON(w, http.StatusOK, toBannerJSON(row))
}

func (h *bannerHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := banner.Delete(r.Context(), h.q, id); err != nil {
		WriteError(w, bannerError(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
