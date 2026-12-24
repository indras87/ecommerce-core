package httpapi

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
)

const maxWishlist = 200

type wishlistHandler struct {
	q   *gen.Queries
	svc *catalog.Service
}

func (h *wishlistHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	rows, total, err := h.svc.ListPublicProducts(r.Context(), catalog.PublicFilter{SavedBy: p.UserID, Limit: limit, Offset: offset})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, NewPage(publicItems(rows), total))
}

// target membaca id produk dan pengguna untuk rute satu produk.
func (h *wishlistHandler) target(w http.ResponseWriter, r *http.Request) (string, int64, bool) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return "", 0, false
	}
	if _, err := h.q.GetProduct(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			err = ErrNotFound("Produk tidak ditemukan")
		}
		WriteError(w, err)
		return "", 0, false
	}
	p, _ := auth.FromContext(r.Context())
	return p.UserID, id, true
}

func (h *wishlistHandler) get(w http.ResponseWriter, r *http.Request) {
	user, id, ok := h.target(w, r)
	if !ok {
		return
	}
	saved, err := h.q.IsWishlisted(r.Context(), gen.IsWishlistedParams{UserID: user, ProductID: id})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]bool{"saved": saved})
}

func (h *wishlistHandler) put(w http.ResponseWriter, r *http.Request) {
	user, id, ok := h.target(w, r)
	if !ok {
		return
	}
	n, err := h.q.CountWishlist(r.Context(), gen.CountWishlistParams{UserID: user, ExceptProductID: id})
	if err != nil {
		WriteError(w, err)
		return
	}
	if n >= maxWishlist {
		WriteError(w, ErrConflict("wishlist_full", "Wishlist sudah penuh (200 produk)"))
		return
	}
	if err := h.q.AddWishlist(r.Context(), gen.AddWishlistParams{UserID: user, ProductID: id}); err != nil {
		WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *wishlistHandler) remove(w http.ResponseWriter, r *http.Request) {
	user, id, ok := h.target(w, r)
	if !ok {
		return
	}
	if err := h.q.RemoveWishlist(r.Context(), gen.RemoveWishlistParams{UserID: user, ProductID: id}); err != nil {
		WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
