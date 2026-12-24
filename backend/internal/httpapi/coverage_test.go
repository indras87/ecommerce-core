package httpapi

import (
	"strings"
	"testing"

	"ecommerce-core/backend/internal/testutil"
)

func TestCSVPhoneAndAuditPayload(t *testing.T) {
	for in, want := range map[string]string{"081234567890": "0812-3456-7890", "62812345678": "6281-2345-678", "0812": "0812", "=12": "'=12"} {
		if got := csvPhone(in); got != want {
			t.Errorf("csvPhone(%q) = %q", in, got)
		}
	}
	for in, want := range map[string]string{``: `{}`, `[1]`: `{}`, `null`: `{}`, `{"password":"x","a":1}`: `{"a":1}`} {
		if got := string(auditPayload([]byte(in))); got != want {
			t.Errorf("auditPayload(%q) = %s", in, got)
		}
	}
}

func TestStockAlertLimit(t *testing.T) {
	h, pool := newAPI(t)
	var last int64
	for range 21 {
		last = testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 1})
		if _, err := pool.Exec(t.Context(), `UPDATE product_variants SET stock=0 WHERE id=$1`, last); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(t.Context(), `INSERT INTO stock_alerts (variant_id, user_id, email) SELECT $1, 'u1', 'u@x.id' WHERE (SELECT count(*) FROM stock_alerts) < 20`, last); err != nil {
			t.Fatal(err)
		}
	}
	wantError(t, do(h, "POST", "/api/stock-alerts", "user", `{"variantId":`+itoa(last)+`}`), 409, "too_many_alerts")
	first := one[int64](t, pool, `SELECT min(variant_id) FROM stock_alerts`)
	if rec := do(h, "POST", "/api/stock-alerts", "user", `{"variantId":`+itoa(first)+`}`); rec.Code != 204 {
		t.Errorf("yang sudah menunggu boleh diulang: %d %s", rec.Code, rec.Body.String())
	}
}

// Harga promo tersimpan di order, jadi refund tidak bisa melebihi yang benar-benar dibayar.
func TestSaleOrderRefundCappedAtPaid(t *testing.T) {
	e := newReturnsEnv(t)
	id, _, _ := e.newOrder(t)
	total := one[int64](t, e.pool, `SELECT total FROM orders WHERE id=$1`, id)
	rec := do(e.h, "POST", refundsPath(id), "admin", `{"amount":`+itoa(total+1)+`,"reason":"Terlalu banyak"}`)
	if rec.Code < 400 || one[int](t, e.pool, `SELECT count(*) FROM refunds`) != 0 {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "error") {
		t.Error("harus ada pesan")
	}
}
