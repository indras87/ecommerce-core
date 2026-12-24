package httpapi

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"ecommerce-core/backend/internal/testutil"
)

func TestOrdersExport(t *testing.T) {
	h, pool := newAPI(t)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 10})
	id := testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{Status: "paid", Items: []testutil.ItemOpts{{VariantID: v, Quantity: 2}}})
	// 23.30 WIB 31 Des = 16.30 UTC: masih masuk 31 Desember.
	if _, err := pool.Exec(t.Context(), `UPDATE orders SET created_at=$2, recipient_name='=HYPERLINK("x");a', phone='081234567890' WHERE id=$1`,
		id, time.Date(2030, 12, 31, 16, 30, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	rec := do(h, "GET", "/api/admin/orders/export?from=2030-12-31&to=2030-12-31&status=paid", "admin", "")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.HasPrefix(body, "\ufeff") || !strings.Contains(rec.Header().Get("Content-Disposition"), "pesanan-2030-12-31-sampai-2030-12-31.csv") {
		t.Fatalf("%d %q %s", rec.Code, rec.Header().Get("Content-Disposition"), body)
	}
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(body, "\ufeff")))
	r.Comma = ';'
	rows, err := r.ReadAll()
	if err != nil || len(rows) != 2 || len(rows[0]) != 20 {
		t.Fatalf("%v %v", err, rows)
	}
	got := rows[1]
	if got[1] != "2030-12-31 23:30" || got[2] != "Dibayar" || got[3] != `'=HYPERLINK("x");a` || got[5] != "0812-3456-7890" || !strings.Contains(got[11], "x2") {
		t.Errorf("baris: %v", got)
	}
	for q, want := range map[string]int{"from=2031-01-01&to=2031-01-01": 1, "from=2030-12-31&to=2030-12-31&status=shipped": 1} {
		rec := do(h, "GET", "/api/admin/orders/export?"+q, "admin", "")
		if n := strings.Count(strings.TrimSpace(rec.Body.String()), "\n") + 1; n != want {
			t.Errorf("%s: %d baris", q, n)
		}
	}
}

func TestOrdersExportLimits(t *testing.T) {
	h, _ := newAPI(t)
	for _, q := range []string{"from=2030-02-01&to=2030-01-01", "from=kemarin", "to=31-12-2030", "from=2030-01-01&to=2031-01-02", "status=aneh"} {
		if rec := do(h, "GET", "/api/admin/orders/export?"+q, "admin", ""); rec.Code != 400 {
			t.Errorf("%s: %d", q, rec.Code)
		}
	}
	if rec := do(h, "GET", "/api/admin/orders/export?from=2030-01-01&to=2031-01-01", "admin", ""); rec.Code != 200 {
		t.Errorf("366 hari: %d", rec.Code)
	}
}

func TestCSVCells(t *testing.T) {
	for in, want := range map[string]string{"=1+1": "'=1+1", "+62": "'+62", "-2": "'-2", "@x": "'@x", "Budi": "Budi", "": ""} {
		if got := csvText(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}
