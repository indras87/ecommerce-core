package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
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

func TestAdjustEndpoint(t *testing.T) {
	h, pool := newInventoryAPI(t)
	id := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 20, SKU: "ADJ-1"})
	path := "/api/admin/inventory/variants/" + itoa(id) + "/adjust"

	rec := do(h, "POST", path, "admin", `{"delta":-3,"note":"Barang rusak di gudang"}`)
	if rec.Code != 200 || rec.Body.String() != `{"variantId":`+itoa(id)+`,"stock":17}`+"\n" {
		t.Fatalf("adjust: %d %q", rec.Code, rec.Body.String())
	}
	var adminID string
	if err := pool.QueryRow(context.Background(), `SELECT admin_user_id FROM inventory_movements WHERE variant_id = $1`, id).Scan(&adminID); err != nil || adminID != "a1" {
		t.Fatalf("adminUserId: %q %v", adminID, err)
	}
	rec = do(h, "POST", path, "admin", `{"delta":-100,"note":"kebanyakan"}`)
	if rec.Code != 409 || errCode(t, rec) != "insufficient_stock" || !strings.Contains(rec.Body.String(), "stok tidak mencukupi") {
		t.Errorf("stok kurang: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "POST", path, "admin", `{"delta":1,"note":"ab"}`); rec.Code != 400 {
		t.Errorf("catatan pendek: %d", rec.Code)
	}
	if rec := do(h, "POST", path, "admin", `{"delta":0,"note":"nol"}`); rec.Code != 400 {
		t.Errorf("delta nol: %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/admin/inventory/variants/9999/adjust", "admin", `{"delta":1,"note":"tidak ada"}`); rec.Code != 404 {
		t.Errorf("varian tidak ada: %d", rec.Code)
	}
	if rec := do(h, "POST", path, "", `{"delta":1,"note":"tanpa token"}`); rec.Code != 401 {
		t.Errorf("tanpa token: %d", rec.Code)
	}
	if rec := do(h, "POST", path, "user", `{"delta":1,"note":"user biasa"}`); rec.Code != 403 {
		t.Errorf("user biasa: %d", rec.Code)
	}
}
