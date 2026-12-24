package httpapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/review"
)

type productPublicHandler struct {
	svc     *catalog.Service
	reviews *review.Service
}

type productPublicJSON struct {
	ID               int64           `json:"id"`
	Name             string          `json:"name"`
	Slug             string          `json:"slug"`
	ShortDescription string          `json:"shortDescription"`
	CategorySlug     string          `json:"categorySlug"`
	Images           json.RawMessage `json:"images"`
	MinPrice         int64           `json:"minPrice"`
	MaxPrice         int64           `json:"maxPrice"`
	CreatedAt        time.Time       `json:"createdAt"`
	Rating           ratingJSON      `json:"rating"`
	// Sale dan CompareAt* terisi hanya saat promo berlaku.
	Sale         *publicSaleJSON `json:"sale"`
	CompareAtMin *int64          `json:"compareAtMin"`
	CompareAtMax *int64          `json:"compareAtMax"`
}

type publicSaleJSON struct {
	Percent int       `json:"percent"`
	EndsAt  time.Time `json:"endsAt"`
}

type ratingJSON struct {
	Average float64 `json:"average"`
	Count   int64   `json:"count"`
}

var publicSorts = []string{"", "newest", "oldest", "price_asc", "price_desc"}

func (h *productPublicHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	search, err := QueryText(r, "search")
	if err != nil {
		WriteError(w, err)
		return
	}
	category, err := QueryText(r, "category")
	if err != nil {
		WriteError(w, err)
		return
	}
	sort := r.URL.Query().Get("sort")
	if !slices.Contains(publicSorts, sort) {
		WriteError(w, ErrBadRequest("invalid_sort", "sort harus newest, oldest, price_asc atau price_desc"))
		return
	}
	rows, total, err := h.svc.ListPublicProducts(r.Context(), catalog.PublicFilter{
		Search: search, Category: category, Sort: sort, SaleOnly: r.URL.Query().Get("sale") == "1",
		Limit: limit, Offset: offset,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	items := publicItems(rows)
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *productPublicHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	d, err := h.svc.GetPublicProduct(r.Context(), id)
	if err != nil {
		WriteError(w, productError(err))
		return
	}
	sum, err := h.reviews.Summary(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := toProductDetailJSON(d)
	out.Reviews = &sum
	WriteJSON(w, http.StatusOK, out)
}

func publicItems(rows []gen.ListPublicProductsRow) []productPublicJSON {
	items := make([]productPublicJSON, len(rows))
	for i, row := range rows {
		items[i] = productPublicJSON{
			ID: row.ID, Name: row.Name, Slug: row.Slug, ShortDescription: row.ShortDescription,
			CategorySlug: row.CategorySlug, Images: row.Images, MinPrice: row.MinPrice, MaxPrice: row.MaxPrice,
			CreatedAt: row.CreatedAt.Time,
			Rating:    ratingJSON{row.RatingAverage, row.RatingCount},
		}
		if row.SalePercent > 0 {
			items[i].Sale = &publicSaleJSON{int(row.SalePercent), row.SaleEndsAt.Time.UTC()}
			lo, hi := row.BaseMinPrice, row.BaseMaxPrice
			items[i].CompareAtMin, items[i].CompareAtMax = &lo, &hi
		}
	}
	return items
}
