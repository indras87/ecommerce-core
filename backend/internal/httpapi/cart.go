package httpapi

import (
	"encoding/json"
	"net/http"

	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
)

type cartHandler struct{ svc *catalog.Service }

type cartLineIn struct {
	VariantID int64 `json:"variantId"`
	Quantity  int   `json:"quantity"`
}

// cartItemJSON memakai pointer dan omitempty agar varian tak ditemukan hanya memuat variantId, found dan available.
type cartItemJSON struct {
	VariantID int64  `json:"variantId"`
	Found     bool   `json:"found"`
	Name      string `json:"name,omitempty"`
	SKU       string `json:"sku,omitempty"`
	Size      string `json:"size,omitempty"`
	Color     string `json:"color,omitempty"`
	Image     string `json:"image,omitempty"`
	Price     int64  `json:"price,omitempty"`
	Stock     *int32 `json:"stock,omitempty"`
	Available bool   `json:"available"`
}

// validate mengembalikan harga dan stok terbaru dari database. Harga dari client tidak pernah dipakai.
func (h *cartHandler) validate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Items []cartLineIn `json:"items"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	if n := len(body.Items); n < 1 || n > 50 {
		WriteError(w, ErrValidation("items", "harus 1 sampai 50 item"))
		return
	}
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
		ids = append(ids, it.VariantID)
	}
	rows, err := h.svc.VariantsByIDs(r.Context(), ids)
	if err != nil {
		WriteError(w, err)
		return
	}
	byID := make(map[int64]gen.GetVariantsByIDsRow, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}

	items := make([]cartItemJSON, 0, len(body.Items))
	for _, it := range body.Items {
		row, ok := byID[it.VariantID]
		if !ok {
			items = append(items, cartItemJSON{VariantID: it.VariantID})
			continue
		}
		var images map[string]string
		if err := json.Unmarshal(row.Images, &images); err != nil {
			WriteError(w, err)
			return
		}
		stock := row.Stock
		items = append(items, cartItemJSON{
			VariantID: it.VariantID, Found: true, Name: row.ProductName, SKU: row.Sku, Size: row.Size,
			Color: row.Color, Image: images[row.Color], Price: row.Price, Stock: &stock,
			Available: stock >= int32(it.Quantity),
		})
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}
