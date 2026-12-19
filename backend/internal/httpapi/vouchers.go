package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/voucher"
)

type voucherHandler struct {
	q   *gen.Queries
	svc *catalog.Service
}

// voucherError mengubah error voucher menjadi 422 dengan kode voucher_*; error lain tetap 500.
func voucherError(err error) error {
	var ve *voucher.Error
	if errors.As(err, &ve) {
		return ErrUnprocessable(ve.Code, ve.Message)
	}
	return err
}

// check menampilkan pratinjau potongan. Subtotal dihitung dari harga varian di database;
// shippingCost dari client hanya untuk tampilan, checkout menghitung ulang dari provider.
func (h *voucherHandler) check(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code         string       `json:"code"`
		Items        []cartLineIn `json:"items"`
		ShippingCost int64        `json:"shippingCost"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	code := voucher.NormalizeCode(body.Code)
	if n := len(code); n < 3 || n > 32 {
		WriteError(w, ErrValidation("code", "harus 3 sampai 32 karakter"))
		return
	}
	if n := len(body.Items); n < 1 || n > 50 {
		WriteError(w, ErrValidation("items", "harus 1 sampai 50 item"))
		return
	}
	if body.ShippingCost < 0 || body.ShippingCost > 100000000 {
		WriteError(w, ErrValidation("shippingCost", "harus 0 sampai 100000000"))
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
	price := make(map[int64]int64, len(rows))
	for _, row := range rows {
		price[row.ID] = row.Price
	}
	var subtotal int64
	for _, it := range body.Items {
		p, ok := price[it.VariantID]
		if !ok {
			WriteError(w, ErrBadRequest("variant_not_found", "Varian tidak ditemukan"))
			return
		}
		subtotal += p * int64(it.Quantity)
	}
	principal, _ := auth.FromContext(r.Context())
	res, err := voucher.Preview(r.Context(), h.q, code, principal.UserID, time.Now(), subtotal, body.ShippingCost)
	if err != nil {
		WriteError(w, voucherError(err))
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"code": strings.ToUpper(res.Voucher.Code), "type": res.Voucher.Type, "subtotal": subtotal,
		"itemDiscount": res.ItemDiscount, "shippingDiscount": res.ShippingDiscount,
	})
}
