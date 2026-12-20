package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/inventory"
)

type inventoryAdminHandler struct {
	pool      *pgxpool.Pool
	q         *gen.Queries
	threshold int
}

type stockVariantJSON struct {
	VariantID   int64  `json:"variantId"`
	ProductID   int64  `json:"productId"`
	ProductName string `json:"productName"`
	SKU         string `json:"sku"`
	Size        string `json:"size"`
	Color       string `json:"color"`
	Price       int64  `json:"price"`
	Stock       int32  `json:"stock"`
}

type movementJSON struct {
	ID              int64     `json:"id"`
	VariantID       int64     `json:"variantId"`
	SKU             string    `json:"sku"`
	Delta           int32     `json:"delta"`
	Reason          string    `json:"reason"`
	StockAfter      int32     `json:"stockAfter"`
	OrderID         *int64    `json:"orderId"`
	ReturnRequestID *int64    `json:"returnRequestId"`
	AdminUserID     *string   `json:"adminUserId"`
	Note            *string   `json:"note"`
	CreatedAt       time.Time `json:"createdAt"`
}

// int8Ptr dan textPtr mengubah kolom nullable menjadi pointer agar JSON memberi null.
func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}

func textPtr(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}

func (h *inventoryAdminHandler) listVariants(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	text, err := QueryText(r, "search")
	if err != nil {
		WriteError(w, err)
		return
	}
	search := catalog.EscapeLike(text)
	rows, err := h.q.ListAdminVariants(r.Context(), gen.ListAdminVariantsParams{Search: search, Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		WriteError(w, err)
		return
	}
	total, err := h.q.CountAdminVariants(r.Context(), search)
	if err != nil {
		WriteError(w, err)
		return
	}
	items := make([]stockVariantJSON, len(rows))
	for i, row := range rows {
		items[i] = stockVariantJSON{row.VariantID, row.ProductID, row.ProductName, row.Sku, row.Size, row.Color, row.Price, row.Stock}
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

func (h *inventoryAdminHandler) lowStock(w http.ResponseWriter, r *http.Request) {
	rows, err := h.q.ListLowStock(r.Context(), int32(h.threshold))
	if err != nil {
		WriteError(w, err)
		return
	}
	items := make([]stockVariantJSON, len(rows))
	for i, row := range rows {
		items[i] = stockVariantJSON{row.VariantID, row.ProductID, row.ProductName, row.Sku, row.Size, row.Color, row.Price, row.Stock}
	}
	WriteJSON(w, http.StatusOK, map[string]any{"threshold": h.threshold, "items": items, "total": len(items)})
}

func (h *inventoryAdminHandler) movements(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var variantID int64
	if v := r.URL.Query().Get("variantId"); v != "" {
		variantID, err = strconv.ParseInt(v, 10, 64)
		if err != nil || variantID < 1 {
			WriteError(w, ErrValidation("variantId", "tidak valid"))
			return
		}
	}
	rows, err := h.q.ListMovements(r.Context(), gen.ListMovementsParams{VariantID: variantID, Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		WriteError(w, err)
		return
	}
	total, err := h.q.CountMovements(r.Context(), variantID)
	if err != nil {
		WriteError(w, err)
		return
	}
	items := make([]movementJSON, len(rows))
	for i, m := range rows {
		items[i] = movementJSON{
			ID: m.ID, VariantID: m.VariantID, SKU: m.Sku, Delta: m.Delta, Reason: m.Reason, StockAfter: m.StockAfter,
			OrderID: int8Ptr(m.OrderID), ReturnRequestID: int8Ptr(m.ReturnRequestID),
			AdminUserID: textPtr(m.AdminUserID), Note: textPtr(m.Note), CreatedAt: m.CreatedAt.Time,
		}
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

type adjustIn struct {
	Delta int    `json:"delta"`
	Note  string `json:"note"`
}

func (h *inventoryAdminHandler) adjust(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in adjustIn
	if err := DecodeJSON(w, r, &in); err != nil {
		WriteError(w, err)
		return
	}
	p, _ := auth.FromContext(r.Context())
	stock, err := inventory.Adjust(r.Context(), h.pool, id, in.Delta, in.Note, p.UserID)
	switch {
	case errors.Is(err, inventory.ErrZeroDelta), errors.Is(err, inventory.ErrDeltaOutOfRange):
		WriteError(w, ErrValidation("delta", "harus bukan nol dan maksimal 100000 dalam nilai absolut"))
		return
	case errors.Is(err, inventory.ErrNoteLength):
		WriteError(w, ErrValidation("note", "harus 3 sampai 255 karakter"))
		return
	case errors.Is(err, inventory.ErrInsufficientStock):
		WriteError(w, ErrConflict("insufficient_stock", "stok tidak mencukupi"))
		return
	case errors.Is(err, inventory.ErrVariantNotFound):
		WriteError(w, ErrNotFound("Varian tidak ditemukan"))
		return
	case err != nil:
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, struct {
		VariantID int64 `json:"variantId"`
		Stock     int32 `json:"stock"`
	}{id, stock})
}
