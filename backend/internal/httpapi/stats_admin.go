package httpapi

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db/gen"
)

const (
	dashboardRecent   = 5
	dashboardLowStock = 10
)

type statsAdminHandler struct {
	q         *gen.Queries
	clock     func() time.Time
	threshold int
}

type chartPoint struct {
	Month      string `json:"month"`
	Total      int64  `json:"total"`
	Successful int64  `json:"successful"`
}

// ordersChart: enam bulan kalender terakhir termasuk bulan ini, urut naik. Batas bulan memakai UTC
// (sama dengan semua waktu di API), bukan zona waktu server atau sesi database.
func (h *statsAdminHandler) ordersChart(w http.ResponseWriter, r *http.Request) {
	rows, err := h.q.OrdersChart(r.Context(), pgtype.Timestamptz{Time: h.clock().UTC(), Valid: true})
	if err != nil {
		WriteError(w, err)
		return
	}
	items := make([]chartPoint, len(rows))
	for i, c := range rows {
		items[i] = chartPoint{c.Month, c.Total, c.Successful}
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

type recentOrderJSON struct {
	ID            int64     `json:"id"`
	Status        string    `json:"status"`
	Total         int64     `json:"total"`
	CustomerEmail string    `json:"customerEmail"`
	CreatedAt     time.Time `json:"createdAt"`
}

type recentProductJSON struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	MinPrice  int64     `json:"minPrice"`
	MaxPrice  int64     `json:"maxPrice"`
	CreatedAt time.Time `json:"createdAt"`
}

type lowStockJSON struct {
	VariantID   int64  `json:"variantId"`
	SKU         string `json:"sku"`
	ProductName string `json:"productName"`
	Stock       int32  `json:"stock"`
}

func (h *statsAdminHandler) dashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orders, err := h.q.ListOrdersAdmin(ctx, gen.ListOrdersAdminParams{Lim: dashboardRecent})
	if err != nil {
		WriteError(w, err)
		return
	}
	products, err := h.q.ListAdminProducts(ctx, gen.ListAdminProductsParams{Lim: dashboardRecent})
	if err != nil {
		WriteError(w, err)
		return
	}
	low, err := h.q.ListLowStockTop(ctx, gen.ListLowStockTopParams{Threshold: int32(h.threshold), Lim: dashboardLowStock})
	if err != nil {
		WriteError(w, err)
		return
	}
	pending, err := h.q.CountPendingReturns(ctx)
	if err != nil {
		WriteError(w, err)
		return
	}
	recentOrders := make([]recentOrderJSON, len(orders))
	for i, o := range orders {
		recentOrders[i] = recentOrderJSON{o.ID, o.Status, o.Total, o.CustomerEmail, o.CreatedAt.Time.UTC()}
	}
	recentProducts := make([]recentProductJSON, len(products))
	for i, p := range products {
		recentProducts[i] = recentProductJSON{p.ID, p.Name, p.MinPrice, p.MaxPrice, p.CreatedAt.Time.UTC()}
	}
	lowItems := make([]lowStockJSON, len(low))
	for i, v := range low {
		lowItems[i] = lowStockJSON{v.VariantID, v.Sku, v.ProductName, v.Stock}
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"recentOrders":   recentOrders,
		"recentProducts": recentProducts,
		"lowStock":       map[string]any{"threshold": h.threshold, "items": lowItems},
		"pendingReturns": pending,
	})
}
