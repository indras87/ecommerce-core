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
	for _, path := range []string{"/api/admin/stats/orders-chart", "/api/admin/dashboard"} {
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

func TestDashboardPendingReturns(t *testing.T) {
	e := newStatsEnv(t, time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC))
	dash := func() map[string]any {
		rec := do(e.h, "GET", "/api/admin/dashboard", "admin", "")
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		return decodeMap(t, rec)
	}
	empty := dash()
	if empty["pendingReturns"] != float64(0) || len(empty["recentOrders"].([]any)) != 0 || len(empty["recentProducts"].([]any)) != 0 ||
		len(empty["lowStock"].(map[string]any)["items"].([]any)) != 0 {
		t.Fatalf("kosong: %v", empty)
	}
	for _, st := range []string{"requested", "approved", "shipped_back", "received", "refunded", "rejected", "cancelled"} {
		id := testutil.MakeOrderRow(t, e.pool, "u1")
		e.exec(t, `INSERT INTO return_requests (order_id, user_id, status, reason, description) VALUES ($1,'u1',$2,'damaged','Jahitan robek saat dibuka')`, id, st)
	}
	if got := dash()["pendingReturns"]; got != float64(3) {
		t.Errorf("pendingReturns: %v want 3 (requested, shipped_back, received)", got)
	}
}

func TestDashboardRecentAndLowStock(t *testing.T) {
	e := newStatsEnv(t, time.Date(2030, 6, 15, 12, 0, 0, 0, time.UTC))
	var orderIDs []int64
	for i := 0; i < 7; i++ {
		orderIDs = append(orderIDs, e.orderAt(t, "paid", fmt.Sprintf("2030-06-0%dT10:00:00Z", i+1)))
	}
	var productIDs []int64
	for i := 0; i < 7; i++ {
		pid := testutil.MakeProduct(t, e.pool, 0)
		productIDs = append(productIDs, pid)
		e.exec(t, `UPDATE products SET created_at = $2::timestamptz WHERE id=$1`, pid, fmt.Sprintf("2030-05-0%dT10:00:00Z", i+1))
		testutil.MakeVariant(t, e.pool, testutil.VariantOpts{ProductID: pid, Size: "S", Price: 50000, Stock: 100})
		testutil.MakeVariant(t, e.pool, testutil.VariantOpts{ProductID: pid, Size: "M", Price: 70000 + int64(i), Stock: 100})
	}
	// 12 varian menipis (stok 0..4 dan 5) dan satu di atas ambang (6)
	pid := testutil.MakeProduct(t, e.pool, 0)
	e.exec(t, `UPDATE products SET created_at = '2030-05-20T10:00:00Z' WHERE id=$1`, pid)
	for i := 0; i < 12; i++ {
		testutil.MakeVariant(t, e.pool, testutil.VariantOpts{ProductID: pid, Size: fmt.Sprintf("L%d", i), Stock: int32(i % 6)})
	}
	testutil.MakeVariant(t, e.pool, testutil.VariantOpts{ProductID: pid, Size: "OK", Stock: 6})

	rec := do(e.h, "GET", "/api/admin/dashboard", "admin", "")
	got := decodeMap(t, rec)
	ro := got["recentOrders"].([]any)
	if len(ro) != 5 || ro[0].(map[string]any)["id"] != float64(orderIDs[6]) || ro[4].(map[string]any)["id"] != float64(orderIDs[2]) {
		t.Errorf("recentOrders harus 5 terbaru: %v", ro)
	}
	if first := ro[0].(map[string]any); first["status"] != "paid" || first["customerEmail"] != "u@x.id" || first["total"] != float64(110000) || first["createdAt"] == nil {
		t.Errorf("bentuk order: %v", first)
	}
	rp := got["recentProducts"].([]any)
	// produk berstok menipis diberi created_at terbaru
	if len(rp) != 5 || rp[0].(map[string]any)["id"] != float64(pid) {
		t.Errorf("recentProducts harus 5 terbaru: %v", rp)
	}
	second := rp[1].(map[string]any)
	if second["id"] != float64(productIDs[6]) || second["minPrice"] != float64(50000) || second["maxPrice"] != float64(70006) || second["name"] == "" {
		t.Errorf("harga produk: %v", second)
	}
	low := got["lowStock"].(map[string]any)
	items := low["items"].([]any)
	if low["threshold"] != float64(5) || len(items) != 10 {
		t.Fatalf("lowStock: %v", low)
	}
	if first := items[0].(map[string]any); first["stock"] != float64(0) || first["sku"] == nil || first["productName"] == nil || first["variantId"] == nil {
		t.Errorf("bentuk lowStock: %v", first)
	}
	for _, it := range items {
		if it.(map[string]any)["stock"].(float64) > 5 {
			t.Errorf("stok di atas ambang masuk: %v", it)
		}
	}
}
