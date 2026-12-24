package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/review"
)

type productAdminHandler struct{ svc *catalog.Service }

type variantJSON struct {
	ID    int64  `json:"id"`
	SKU   string `json:"sku"`
	Size  string `json:"size"`
	Color string `json:"color"`
	Price int64  `json:"price"`
	Stock int32  `json:"stock"`
	// CompareAtPrice adalah harga sebelum promo; null bila tidak sedang promo.
	CompareAtPrice *int64 `json:"compareAtPrice"`
}

func toVariantJSON(v gen.ProductVariant) variantJSON {
	return variantJSON{ID: v.ID, SKU: v.Sku, Size: v.Size, Color: v.Color, Price: v.Price, Stock: v.Stock}
}

type productDetailJSON struct {
	ID               int64           `json:"id"`
	Name             string          `json:"name"`
	Slug             string          `json:"slug"`
	ShortDescription string          `json:"shortDescription"`
	Description      string          `json:"description"`
	CategorySlug     string          `json:"categorySlug"`
	SizeGuide        string          `json:"sizeGuide"`
	WeightGrams      int32           `json:"weightGrams"`
	Images           json.RawMessage `json:"images"`
	Photos           json.RawMessage `json:"photos"`
	MinPrice         *int64          `json:"minPrice"`
	MaxPrice         *int64          `json:"maxPrice"`
	Variants         []variantJSON   `json:"variants"`
	CreatedAt        time.Time       `json:"createdAt"`
	// Sale: admin melihat pengaturannya; publik hanya saat berlaku.
	Sale         *catalog.Sale   `json:"sale"`
	CompareAtMin *int64          `json:"compareAtMin"`
	CompareAtMax *int64          `json:"compareAtMax"`
	Reviews      *review.Summary `json:"reviews,omitempty"` // hanya di halaman produk publik
}

// priceRange mengembalikan harga terendah dan tertinggi; nil jika produk belum punya varian.
func priceRange(vs []gen.ProductVariant) (lo, hi *int64) {
	for _, v := range vs {
		price := v.Price
		if lo == nil || price < *lo {
			lo = &price
		}
		if hi == nil || price > *hi {
			hi = &price
		}
	}
	return lo, hi
}

func toProductDetailJSON(d catalog.ProductDetail) productDetailJSON {
	p := d.Product
	lo, hi := priceRange(d.Variants)
	vs := make([]variantJSON, len(d.Variants))
	for i, v := range d.Variants {
		vs[i] = toVariantJSON(v)
		if base, ok := d.BasePrices[v.ID]; ok {
			vs[i].CompareAtPrice = &base
		}
	}
	var baseLo, baseHi *int64
	for _, base := range d.BasePrices {
		b := base
		if baseLo == nil || b < *baseLo {
			baseLo = &b
		}
		if baseHi == nil || b > *baseHi {
			baseHi = &b
		}
	}
	return productDetailJSON{
		ID: p.ID, Name: p.Name, Slug: p.Slug, ShortDescription: p.ShortDescription, Description: p.Description,
		CategorySlug: d.CategorySlug, SizeGuide: d.SizeGuide, WeightGrams: p.WeightGrams, Images: p.Images, Photos: p.Photos,
		MinPrice: lo, MaxPrice: hi, Variants: vs, CreatedAt: p.CreatedAt.Time,
		Sale: d.Sale, CompareAtMin: baseLo, CompareAtMax: baseHi,
	}
}

type productListItemJSON struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	CategorySlug string    `json:"categorySlug"`
	MinPrice     *int64    `json:"minPrice"`
	MaxPrice     *int64    `json:"maxPrice"`
	VariantCount int64     `json:"variantCount"`
	TotalStock   int64     `json:"totalStock"`
	Image        string    `json:"image"`
	CreatedAt    time.Time `json:"createdAt"`
}

// productError mengubah error service menjadi APIError; error lain tetap 500.
func productError(err error) error {
	var ve *catalog.ValidationError
	switch {
	case errors.As(err, &ve):
		return ErrValidation(ve.Field, ve.Message)
	case errors.Is(err, catalog.ErrImageRequired):
		return ErrUnprocessable("image_required", "Setiap warna yang dipakai varian harus punya gambar")
	case errors.Is(err, catalog.ErrSKUTaken):
		return ErrConflict("sku_taken", "SKU sudah dipakai")
	case errors.Is(err, catalog.ErrVariantExists):
		return ErrConflict("variant_exists", "Kombinasi ukuran dan warna sudah ada")
	case errors.Is(err, catalog.ErrNotFound):
		return ErrNotFound("Produk tidak ditemukan")
	}
	return err
}

func (h *productAdminHandler) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		catalog.ProductInput
		Variants []catalog.VariantInput `json:"variants"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	d, err := h.svc.CreateProduct(r.Context(), body.ProductInput, body.Variants)
	if err != nil {
		WriteError(w, productError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, toProductDetailJSON(d))
}

func (h *productAdminHandler) list(w http.ResponseWriter, r *http.Request) {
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
	rows, total, err := h.svc.ListAdminProducts(r.Context(), catalog.ProductFilter{
		Search: search, Category: category,
		Limit: limit, Offset: offset,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	items := make([]productListItemJSON, len(rows))
	for i, row := range rows {
		item := productListItemJSON{
			ID: row.ID, Name: row.Name, Slug: row.Slug, CategorySlug: row.CategorySlug,
			VariantCount: row.VariantCount, TotalStock: row.TotalStock, Image: row.Image, CreatedAt: row.CreatedAt.Time,
		}
		if row.VariantCount > 0 {
			lo, hi := row.MinPrice, row.MaxPrice
			item.MinPrice, item.MaxPrice = &lo, &hi
		}
		items[i] = item
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *productAdminHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	d, err := h.svc.GetProductAdmin(r.Context(), id)
	if err != nil {
		WriteError(w, productError(err))
		return
	}
	WriteJSON(w, http.StatusOK, toProductDetailJSON(d))
}

// variantError menerjemahkan error service untuk endpoint varian; ErrNotFound berarti varian tidak ada.
func variantError(err error) error {
	if errors.Is(err, catalog.ErrNotFound) {
		return ErrNotFound("Varian tidak ditemukan")
	}
	return productError(err)
}

func (h *productAdminHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in catalog.ProductInput
	if err := DecodeJSON(w, r, &in); err != nil {
		WriteError(w, err)
		return
	}
	d, err := h.svc.UpdateProduct(r.Context(), id, in)
	if err != nil {
		WriteError(w, productError(err))
		return
	}
	WriteJSON(w, http.StatusOK, toProductDetailJSON(d))
}

func (h *productAdminHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := h.svc.DeleteProduct(r.Context(), id); err != nil {
		WriteError(w, productError(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *productAdminHandler) addVariant(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in catalog.VariantInput
	if err := DecodeJSON(w, r, &in); err != nil {
		WriteError(w, err)
		return
	}
	v, err := h.svc.AddVariant(r.Context(), id, in)
	if err != nil {
		WriteError(w, productError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, toVariantJSON(v))
}

func (h *productAdminHandler) updateVariant(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in catalog.VariantUpdate
	if err := DecodeJSON(w, r, &in); err != nil {
		WriteError(w, err)
		return
	}
	v, err := h.svc.UpdateVariant(r.Context(), id, in)
	if err != nil {
		WriteError(w, variantError(err))
		return
	}
	WriteJSON(w, http.StatusOK, toVariantJSON(v))
}

func (h *productAdminHandler) deleteVariant(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := h.svc.DeleteVariant(r.Context(), id); err != nil {
		WriteError(w, variantError(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
