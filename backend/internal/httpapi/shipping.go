package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/shipping"
)

type shippingHandler struct {
	svc    *catalog.Service
	prov   shipping.Provider
	origin shipping.Origin
}

type addressIn struct {
	RecipientName string `json:"recipientName"`
	Phone         string `json:"phone"`
	Address       string `json:"address"`
	District      string `json:"district"`
	City          string `json:"city"`
	Province      string `json:"province"`
	PostalCode    string `json:"postalCode"`
	AreaID        string `json:"areaId"`
}

// toShipping memangkas spasi di tepi field teks agar yang tersimpan sama dengan yang divalidasi.
func (a addressIn) toShipping() shipping.Address {
	t := strings.TrimSpace
	return shipping.Address{
		RecipientName: t(a.RecipientName), Phone: a.Phone, Address: t(a.Address), District: t(a.District),
		City: t(a.City), Province: t(a.Province), PostalCode: a.PostalCode, AreaID: t(a.AreaID),
	}
}

type rateJSON struct {
	Courier       string `json:"courier"`
	Service       string `json:"service"`
	Price         int64  `json:"price"`
	EstimatedDays string `json:"estimatedDays"`
}

// rates menghitung berat dari database (bukan dari request) lalu meminta tarif ke provider.
// Varian yang sama pada beberapa baris dijumlahkan.
func (h *shippingHandler) rates(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Address addressIn    `json:"address"`
		Items   []cartLineIn `json:"items"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	dest := body.Address.toShipping()
	if err := dest.Validate(); err != nil {
		var ve *shipping.ValidationError
		if errors.As(err, &ve) {
			WriteError(w, ErrValidation(ve.Field, ve.Message))
			return
		}
		WriteError(w, err)
		return
	}
	if n := len(body.Items); n < 1 || n > 50 {
		WriteError(w, ErrValidation("items", "harus 1 sampai 50 item"))
		return
	}
	qty := make(map[int64]int, len(body.Items))
	ids := make([]int64, 0, len(body.Items))
	for _, it := range body.Items {
		if it.VariantID < 1 {
			WriteError(w, ErrValidation("variantId", "tidak valid"))
			return
		}
		if it.Quantity < 1 || it.Quantity > 20 {
			WriteError(w, ErrValidation("quantity", "harus 1 sampai 20"))
			return
		}
		if _, dup := qty[it.VariantID]; !dup {
			ids = append(ids, it.VariantID)
		}
		qty[it.VariantID] += it.Quantity
	}
	rows, err := h.svc.VariantsByIDs(r.Context(), ids)
	if err != nil {
		WriteError(w, err)
		return
	}
	if len(rows) != len(ids) {
		WriteError(w, ErrBadRequest("variant_not_found", "Varian tidak ditemukan"))
		return
	}
	var weight int
	items := make([]shipping.Item, 0, len(rows))
	for _, row := range rows {
		q := qty[row.ID]
		weight += int(row.WeightGrams) * q
		items = append(items, shipping.Item{Name: row.ProductName, Value: row.Price, WeightGrams: int(row.WeightGrams), Quantity: q})
	}
	rates, err := h.prov.Rates(r.Context(), shipping.RateRequest{Origin: h.origin, Destination: dest, WeightGrams: weight, Items: items})
	if err != nil {
		slog.Error("provider shipping gagal", "provider", h.prov.Name(), "error", err)
		WriteError(w, &APIError{http.StatusBadGateway, "shipping_provider_error", "Gagal mengambil tarif pengiriman", nil})
		return
	}
	out := make([]rateJSON, 0, len(rates))
	for _, rt := range rates {
		out = append(out, rateJSON{rt.Courier, rt.Service, rt.Price, rt.EstimatedDays})
	}
	WriteJSON(w, http.StatusOK, map[string]any{"rates": out})
}
