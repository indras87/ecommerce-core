package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db/gen"
)

const (
	dashboardDays    = 30
	dashboardRecent  = 5
	dashboardReturns = 4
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
	CustomerName  string    `json:"customerName"`
	CustomerEmail string    `json:"customerEmail"`
	ProductName   string    `json:"productName"`
	Image         string    `json:"image"`
	ItemCount     int64     `json:"itemCount"`
	CreatedAt     time.Time `json:"createdAt"`
}

type lowStockJSON struct {
	VariantID   int64  `json:"variantId"`
	SKU         string `json:"sku"`
	ProductName string `json:"productName"`
	Size        string `json:"size"`
	Color       string `json:"color"`
	Image       string `json:"image"`
	Stock       int32  `json:"stock"`
}

type pendingReturnJSON struct {
	ID          int64     `json:"id"`
	OrderID     int64     `json:"orderId"`
	Status      string    `json:"status"`
	Reason      string    `json:"reason"`
	ProductName string    `json:"productName"`
	Image       string    `json:"image"`
	CreatedAt   time.Time `json:"createdAt"`
}

type recentCustomerJSON struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Orders       int64     `json:"orders"`
	FirstOrderAt time.Time `json:"firstOrderAt"`
}

type topProductJSON struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Image    string `json:"image"`
	MinPrice int64  `json:"minPrice"`
	MaxPrice int64  `json:"maxPrice"`
	Quantity int64  `json:"quantity"`
	Amount   int64  `json:"amount"`
}

type shareJSON struct {
	Name  string `json:"name"`
	Value int64  `json:"value"`
}

// metricJSON: nilai 30 hari terakhir, 30 hari sebelumnya, dan rincian hariannya untuk garis tren.
type metricJSON struct {
	Value    int64   `json:"value"`
	Previous int64   `json:"previous"`
	Daily    []int64 `json:"daily"`
}

func metric(rows []gen.SalesDailyRow, pick func(gen.SalesDailyRow) int64) metricJSON {
	m := metricJSON{Daily: make([]int64, 0, dashboardDays)}
	for i, r := range rows {
		if i < len(rows)-dashboardDays {
			m.Previous += pick(r)
			continue
		}
		m.Value += pick(r)
		m.Daily = append(m.Daily, pick(r))
	}
	return m
}

// topShares menyisakan n baris teratas dan menjumlahkan sisanya sebagai "Lainnya". rows sudah urut turun.
func topShares(rows []shareJSON, n int) []shareJSON {
	if len(rows) <= n+1 {
		return rows
	}
	rest := shareJSON{Name: "Lainnya"}
	for _, r := range rows[n:] {
		rest.Value += r.Value
	}
	return append(rows[:n:n], rest)
}

// counts: angka di menu admin, dipanggil di setiap halaman admin.
func (h *statsAdminHandler) counts(w http.ResponseWriter, r *http.Request) {
	c, err := h.q.AdminCounts(r.Context(), int32(h.threshold))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"ordersToShip": c.OrdersToShip, "pendingReturns": c.PendingReturns, "lowStock": c.LowStock})
}

func (h *statsAdminHandler) dashboard(w http.ResponseWriter, r *http.Request) {
	out, err := h.dashboardData(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, out)
}

func (h *statsAdminHandler) dashboardData(ctx context.Context) (map[string]any, error) {
	// Awal hari UTC, 30 hari termasuk hari ini.
	since := pgtype.Timestamptz{Time: h.clock().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1-dashboardDays), Valid: true}

	daily, err := h.q.SalesDaily(ctx, since)
	if err != nil {
		return nil, err
	}
	categories, err := h.q.SalesByCategory(ctx, since)
	if err != nil {
		return nil, err
	}
	provinces, err := h.q.OrdersByProvince(ctx, since)
	if err != nil {
		return nil, err
	}
	top, err := h.q.TopProducts(ctx, gen.TopProductsParams{Since: since, Lim: dashboardRecent})
	if err != nil {
		return nil, err
	}
	customers, err := h.q.RecentCustomers(ctx, dashboardRecent)
	if err != nil {
		return nil, err
	}
	orders, err := h.q.RecentOrders(ctx, dashboardRecent)
	if err != nil {
		return nil, err
	}
	low, err := h.q.ListLowStockTop(ctx, gen.ListLowStockTopParams{Threshold: int32(h.threshold), Lim: dashboardRecent})
	if err != nil {
		return nil, err
	}
	returns, err := h.q.PendingReturnsTop(ctx, dashboardReturns)
	if err != nil {
		return nil, err
	}

	categoryShares := make([]shareJSON, len(categories))
	for i, c := range categories {
		categoryShares[i] = shareJSON{c.Name, c.Amount}
		if c.Name == "" {
			categoryShares[i].Name = "Produk dihapus"
		}
	}
	provinceShares := make([]shareJSON, len(provinces))
	for i, p := range provinces {
		provinceShares[i] = shareJSON{p.Province, p.Orders}
	}
	topProducts := make([]topProductJSON, len(top))
	for i, p := range top {
		topProducts[i] = topProductJSON{p.ID, p.Name, p.Category, p.ImageUrl, p.MinPrice, p.MaxPrice, p.Quantity, p.Amount}
	}
	recentCustomers := make([]recentCustomerJSON, len(customers))
	for i, c := range customers {
		recentCustomers[i] = recentCustomerJSON{c.UserID, c.Name, c.Email, c.Orders, c.FirstOrderAt.Time.UTC()}
	}
	recentOrders := make([]recentOrderJSON, len(orders))
	for i, o := range orders {
		recentOrders[i] = recentOrderJSON{o.ID, o.Status, o.Total, o.CustomerName, o.CustomerEmail, o.ProductName, o.ImageUrl, o.ItemCount, o.CreatedAt.Time.UTC()}
	}
	lowItems := make([]lowStockJSON, len(low))
	for i, v := range low {
		lowItems[i] = lowStockJSON{v.VariantID, v.Sku, v.ProductName, v.Size, v.Color, v.ImageUrl, v.Stock}
	}
	pendingReturns := make([]pendingReturnJSON, len(returns))
	for i, x := range returns {
		pendingReturns[i] = pendingReturnJSON{x.ID, x.OrderID, x.Status, x.Reason, x.ProductName, x.ImageUrl, x.RequestedAt.Time.UTC()}
	}
	return map[string]any{
		"days":            dashboardDays,
		"revenue":         metric(daily, func(r gen.SalesDailyRow) int64 { return r.Revenue }),
		"orders":          metric(daily, func(r gen.SalesDailyRow) int64 { return r.Orders }),
		"customers":       metric(daily, func(r gen.SalesDailyRow) int64 { return r.Customers }),
		"categories":      topShares(categoryShares, 3),
		"provinces":       topShares(provinceShares, 5),
		"topProducts":     topProducts,
		"recentCustomers": recentCustomers,
		"recentOrders":    recentOrders,
		"lowStock":        map[string]any{"threshold": h.threshold, "items": lowItems},
		"returns":         pendingReturns,
	}, nil
}
