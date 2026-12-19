package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/testutil"
)

func newInventoryAPI(t *testing.T) (http.Handler, *pgxpool.Pool) {
	t.Helper()
	pool := testutil.NewDB(t)
	return NewRouter(Deps{Pool: pool, Verifier: auth.Fake(testVerifier), LowStockThreshold: 5}), pool
}

func TestLowStockInclusiveThreshold(t *testing.T) {
	h, pool := newInventoryAPI(t)
	atLimit := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5, SKU: "LOW-5"})
	testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 6, SKU: "OK-6"})

	rec := do(h, "GET", "/api/admin/inventory/low-stock", "admin", "")
	if rec.Code != 200 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	var got struct {
		Threshold int `json:"threshold"`
		Items     []struct {
			VariantID int64  `json:"variantId"`
			SKU       string `json:"sku"`
			Stock     int32  `json:"stock"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Threshold != 5 || got.Total != 1 || len(got.Items) != 1 || got.Items[0].VariantID != atLimit || got.Items[0].Stock != 5 {
		t.Fatalf("low-stock: %+v", got)
	}
}

func TestMovementsFilter(t *testing.T) {
	h, pool := newInventoryAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	_, vids := createKaos(t, h)

	rec := do(h, "GET", "/api/admin/inventory/movements", "admin", "")
	if page := decodeMap(t, rec); rec.Code != 200 || page["total"] != float64(2) {
		t.Fatalf("semua: %d %q", rec.Code, rec.Body.String())
	}
	rec = do(h, "GET", "/api/admin/inventory/movements?variantId="+itoa(vids[1]), "admin", "")
	page := decodeMap(t, rec)
	items := page["items"].([]any)
	if rec.Code != 200 || page["total"] != float64(1) || len(items) != 1 {
		t.Fatalf("filter: %d %q", rec.Code, rec.Body.String())
	}
	m := items[0].(map[string]any)
	if m["reason"] != "initial" || m["sku"] != "KP-XL-BLK" || m["orderId"] != nil || m["adminUserId"] != nil {
		t.Fatalf("isi movement: %v", m)
	}
	if rec := do(h, "GET", "/api/admin/inventory/movements?variantId=abc", "admin", ""); rec.Code != 400 {
		t.Errorf("variantId tidak valid: %d", rec.Code)
	}
}

func TestInventoryReadListsAndAuth(t *testing.T) {
	h, pool := newInventoryAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	createKaos(t, h)

	rec := do(h, "GET", "/api/admin/inventory/variants?search=polos", "admin", "")
	if page := decodeMap(t, rec); rec.Code != 200 || page["total"] != float64(2) {
		t.Fatalf("variants: %d %q", rec.Code, rec.Body.String())
	}
	rec = do(h, "GET", "/api/admin/inventory/variants?search=KP-XL", "admin", "")
	if page := decodeMap(t, rec); page["total"] != float64(1) {
		t.Fatalf("search sku: %q", rec.Body.String())
	}
	for _, p := range []string{"/api/admin/inventory/variants", "/api/admin/inventory/low-stock", "/api/admin/inventory/movements"} {
		if rec := do(h, "GET", p, "", ""); rec.Code != 401 {
			t.Errorf("%s tanpa token: %d", p, rec.Code)
		}
		if rec := do(h, "GET", p, "user", ""); rec.Code != 403 {
			t.Errorf("%s user biasa: %d", p, rec.Code)
		}
	}
}
