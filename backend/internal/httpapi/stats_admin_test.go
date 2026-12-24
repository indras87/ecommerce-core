package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/testutil"
)

type statsEnv struct {
	h    http.Handler
	pool *pgxpool.Pool
}

func newStatsEnv(t *testing.T, now time.Time) statsEnv {
	t.Helper()
	pool := testutil.NewDB(t)
	return statsEnv{NewRouter(Deps{Pool: pool, Verifier: testVerifier, LowStockThreshold: 5, Clock: func() time.Time { return now }}), pool}
}

func (e statsEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// orderAt membuat order dengan status dan created_at tertentu (created_at diberikan sebagai teks ber-offset).
func (e statsEnv) orderAt(t *testing.T, status, createdAt string) int64 {
	t.Helper()
	id := testutil.MakeOrderRow(t, e.pool, "u1")
	e.exec(t, `UPDATE orders SET status=$2, created_at=$3::timestamptz WHERE id=$1`, id, status, createdAt)
	return id
}

type point struct {
	Month      string
	Total      float64
	Successful float64
}

func (e statsEnv) chart(t *testing.T) []point {
	t.Helper()
	rec := do(e.h, "GET", "/api/admin/stats/orders-chart", "admin", "")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	var out []point
	for _, it := range decodeMap(t, rec)["items"].([]any) {
		m := it.(map[string]any)
		out = append(out, point{m["month"].(string), m["total"].(float64), m["successful"].(float64)})
	}
	return out
}

func TestStatsAdminOnly(t *testing.T) {
	e := newStatsEnv(t, time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC))
	for _, path := range []string{"/api/admin/stats/orders-chart", "/api/admin/dashboard", "/api/admin/counts"} {
		if rec := do(e.h, "GET", path, "", ""); rec.Code != 401 {
			t.Errorf("%s tanpa login: %d", path, rec.Code)
		}
		if rec := do(e.h, "GET", path, "user", ""); rec.Code != 403 {
			t.Errorf("%s non-admin: %d", path, rec.Code)
		}
	}
}

func TestOrdersChartSixMonths(t *testing.T) {
	e := newStatsEnv(t, time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC))
	// kosong: tetap enam bulan, semuanya nol
	empty := e.chart(t)
	if len(empty) != 6 || empty[0].Month != "2030-01" || empty[5].Month != "2030-06" {
		t.Fatalf("kosong: %v", empty)
	}
	for _, p := range empty {
		if p.Total != 0 || p.Successful != 0 {
			t.Fatalf("kosong harus nol: %v", empty)
		}
	}

	e.orderAt(t, "paid", "2029-12-31T23:59:59Z")      // sebelum jendela
	e.orderAt(t, "paid", "2030-01-01T00:00:00Z")      // awal jendela, termasuk
	e.orderAt(t, "paid", "2030-02-28T18:00:00-07:00") // = 2030-03-01 01:00 UTC → Maret
	e.orderAt(t, "cancelled", "2030-03-31T23:59:59Z")
	e.orderAt(t, "pending_payment", "2030-03-15T00:00:00Z")
	e.orderAt(t, "delivered", "2030-04-01T00:00:00Z") // tepat awal April
	e.orderAt(t, "shipped", "2030-04-10T10:00:00Z")
	e.orderAt(t, "refunded", "2030-04-11T10:00:00Z")
	e.orderAt(t, "paid", "2030-06-30T23:59:59Z")
	e.orderAt(t, "paid", "2030-07-01T00:00:00Z") // bulan depan, di luar jendela

	want := []point{
		{"2030-01", 1, 1},
		{"2030-02", 0, 0},
		{"2030-03", 3, 1}, // paid (offset), cancelled, pending_payment
		{"2030-04", 3, 3},
		{"2030-05", 0, 0},
		{"2030-06", 1, 1},
	}
	got := e.chart(t)
	if len(got) != 6 {
		t.Fatalf("harus 6 elemen: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("bulan %d: got %v want %v", i, got[i], want[i])
		}
	}
}

func TestOrdersChartUsesUTCMonthAndCrossesYear(t *testing.T) {
	// 2030-01-01 03:00 WIB = 2029-12-31 20:00 UTC → bulan berjalan adalah Desember 2029 (UTC).
	wib := time.FixedZone("WIB", 7*3600)
	e := newStatsEnv(t, time.Date(2030, 1, 1, 3, 0, 0, 0, wib))
	e.orderAt(t, "paid", "2029-12-31T21:00:00Z")
	e.orderAt(t, "paid", "2030-01-01T00:00:00Z") // di luar jendela karena "sekarang" masih Desember UTC
	got := e.chart(t)
	months := []string{"2029-07", "2029-08", "2029-09", "2029-10", "2029-11", "2029-12"}
	if len(got) != 6 {
		t.Fatal(got)
	}
	for i, m := range months {
		if got[i].Month != m {
			t.Errorf("bulan %d: %s want %s", i, got[i].Month, m)
		}
	}
	if got[5].Total != 1 || got[5].Successful != 1 {
		t.Errorf("Desember: %v", got[5])
	}
}

func (e statsEnv) get(t *testing.T, path string) map[string]any {
	t.Helper()
	rec := do(e.h, "GET", path, "admin", "")
	if rec.Code != 200 {
		t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
	}
	return decodeMap(t, rec)
}

func list(m map[string]any, key string) []map[string]any {
	raw := m[key].([]any)
	out := make([]map[string]any, len(raw))
	for i, v := range raw {
		out[i] = v.(map[string]any)
	}
	return out
}

func TestDashboardEmpty(t *testing.T) {
	e := newStatsEnv(t, time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC))
	got := e.get(t, "/api/admin/dashboard")
	for _, k := range []string{"categories", "provinces", "topProducts", "recentCustomers", "recentOrders", "returns"} {
		if n := len(list(got, k)); n != 0 {
			t.Errorf("%s harus kosong: %d", k, n)
		}
	}
	for _, k := range []string{"revenue", "orders", "customers"} {
		m := got[k].(map[string]any)
		if m["value"] != float64(0) || m["previous"] != float64(0) || len(m["daily"].([]any)) != 30 {
			t.Errorf("%s: %v", k, m)
		}
	}
	if c := e.get(t, "/api/admin/counts"); c["ordersToShip"] != float64(0) || c["pendingReturns"] != float64(0) || c["lowStock"] != float64(0) {
		t.Errorf("counts: %v", c)
	}
}

func TestAdminCounts(t *testing.T) {
	e := newStatsEnv(t, time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC))
	for _, st := range []string{"requested", "approved", "shipped_back", "received", "refunded", "rejected", "cancelled"} {
		id := testutil.MakeOrderRow(t, e.pool, "u1")
		e.exec(t, `INSERT INTO return_requests (order_id, user_id, status, reason, description) VALUES ($1,'u1',$2,'damaged','Jahitan robek saat dibuka')`, id, st)
	}
	e.orderAt(t, "paid", "2030-06-01T00:00:00Z")
	e.orderAt(t, "paid", "2029-01-01T00:00:00Z") // order lama tetap harus dikirim
	e.orderAt(t, "shipped", "2030-06-01T00:00:00Z")
	for _, stock := range []int32{0, 5, 6} {
		testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: stock})
	}
	c := e.get(t, "/api/admin/counts")
	if c["ordersToShip"] != float64(2) || c["pendingReturns"] != float64(3) || c["lowStock"] != float64(2) {
		t.Errorf("counts: %v", c)
	}
	if n := len(list(e.get(t, "/api/admin/dashboard"), "returns")); n != 3 {
		t.Errorf("returns: %d want 3 (requested, shipped_back, received)", n)
	}
}

func TestDashboardSalesWindow(t *testing.T) {
	// Periode berjalan 2030-05-17 sampai 2030-06-15, pembanding 2030-04-17 sampai 2030-05-16 (hari UTC).
	e := newStatsEnv(t, time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC))
	owned := func(user, status, at string) int64 {
		id := testutil.MakeOrderRow(t, e.pool, user)
		e.exec(t, `UPDATE orders SET status=$2, created_at=$3::timestamptz WHERE id=$1`, id, status, at)
		return id
	}
	owned("lama", "paid", "2030-04-16T23:59:59Z")   // sebelum kedua periode
	owned("a", "delivered", "2030-04-17T00:00:00Z") // hari pertama pembanding
	owned("a", "paid", "2030-05-16T23:59:59Z")      // hari terakhir pembanding
	owned("b", "paid", "2030-05-17T00:00:00Z")      // hari pertama periode
	refunded := owned("b", "shipped", "2030-06-15T10:00:00Z")
	e.exec(t, `UPDATE orders SET refunded_amount=10000 WHERE id=$1`, refunded)
	owned("lama", "paid", "2030-06-15T11:00:00Z")   // pelanggan lama, bukan pelanggan baru
	owned("c", "cancelled", "2030-06-14T00:00:00Z") // tidak dihitung sebagai penjualan, tetap pelanggan baru

	got := e.get(t, "/api/admin/dashboard")
	for k, want := range map[string][2]float64{"revenue": {320000, 220000}, "orders": {3, 2}, "customers": {2, 1}} {
		m := got[k].(map[string]any)
		if m["value"] != want[0] || m["previous"] != want[1] {
			t.Errorf("%s: %v want %v", k, m, want)
		}
	}
	daily := got["orders"].(map[string]any)["daily"].([]any)
	if len(daily) != 30 || daily[0] != float64(1) || daily[29] != float64(2) {
		t.Errorf("daily: %v", daily)
	}
	cust := list(got, "recentCustomers")
	if len(cust) != 4 || cust[0]["id"] != "c" || cust[3]["id"] != "lama" || cust[3]["orders"] != float64(2) {
		t.Errorf("recentCustomers: %v", cust)
	}
}

func TestDashboardSharesAndTopProducts(t *testing.T) {
	e := newStatsEnv(t, time.Now().Add(time.Hour)) // MakeOrderWithItems memakai created_at = now()
	var ids []int64
	for i := 0; i < 6; i++ {
		pid := testutil.MakeProduct(t, e.pool, 0)
		ids = append(ids, pid)
		v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{ProductID: pid, Price: int64(i+1) * 10000, Stock: 50})
		o := testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: "paid", Items: []testutil.ItemOpts{{VariantID: v, Quantity: 2}}})
		e.exec(t, `UPDATE orders SET province=$2 WHERE id=$1`, o, fmt.Sprintf("Provinsi %d", i))
	}
	// Belum dibayar: tidak masuk penjualan.
	v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Price: 900000, Stock: 50})
	testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Items: []testutil.ItemOpts{{VariantID: v, Quantity: 1}}})

	got := e.get(t, "/api/admin/dashboard")
	cat := list(got, "categories")
	if len(cat) != 4 || cat[0]["value"] != float64(120000) || cat[3]["name"] != "Lainnya" || cat[3]["value"] != float64(20000+40000+60000) {
		t.Errorf("categories: %v", cat)
	}
	if prov := list(got, "provinces"); len(prov) != 6 { // enam provinsi muat tanpa "Lainnya"
		t.Errorf("provinces: %v", prov)
	}
	top := list(got, "topProducts")
	if len(top) != 5 || top[0]["id"] != float64(ids[5]) || top[0]["quantity"] != float64(2) || top[0]["amount"] != float64(120000) || top[0]["minPrice"] != float64(60000) {
		t.Errorf("topProducts: %v", top)
	}
	first := list(got, "recentOrders")[0]
	if first["status"] != "pending_payment" || first["productName"] == "" || first["itemCount"] != float64(1) {
		t.Errorf("recentOrders: %v", first)
	}
}

func TestDashboardRecentAndLowStock(t *testing.T) {
	e := newStatsEnv(t, time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC))
	var orderIDs []int64
	for i := 0; i < 7; i++ {
		orderIDs = append(orderIDs, e.orderAt(t, "paid", fmt.Sprintf("2030-06-0%dT10:00:00Z", i+1)))
	}
	pid := testutil.MakeProduct(t, e.pool, 0)
	e.exec(t, `UPDATE products SET images='{"black":"https://x.id/hitam.jpg"}' WHERE id=$1`, pid)
	for i := 0; i < 12; i++ {
		testutil.MakeVariant(t, e.pool, testutil.VariantOpts{ProductID: pid, Size: fmt.Sprintf("L%d", i), Stock: int32(i % 6)})
	}
	testutil.MakeVariant(t, e.pool, testutil.VariantOpts{ProductID: pid, Size: "OK", Stock: 6})

	got := e.get(t, "/api/admin/dashboard")
	ro := list(got, "recentOrders")
	if len(ro) != 5 || ro[0]["id"] != float64(orderIDs[6]) || ro[4]["id"] != float64(orderIDs[2]) {
		t.Errorf("recentOrders harus 5 terbaru: %v", ro)
	}
	if ro[0]["status"] != "paid" || ro[0]["customerEmail"] != "u@x.id" || ro[0]["total"] != float64(110000) || ro[0]["createdAt"] == nil {
		t.Errorf("bentuk order: %v", ro[0])
	}
	low := got["lowStock"].(map[string]any)
	items := list(low, "items")
	if low["threshold"] != float64(5) || len(items) != 5 {
		t.Fatalf("lowStock: %v", low)
	}
	if f := items[0]; f["stock"] != float64(0) || f["sku"] == nil || f["productName"] == nil || f["variantId"] == nil || f["color"] != "black" || f["image"] != "https://x.id/hitam.jpg" {
		t.Errorf("bentuk lowStock: %v", f)
	}
	for _, it := range items {
		if it["stock"].(float64) > 5 {
			t.Errorf("stok di atas ambang masuk: %v", it)
		}
	}
}
