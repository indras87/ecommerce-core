package httpapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/testutil"
)

type cartResp struct {
	Items []struct {
		VariantID int64  `json:"variantId"`
		Found     bool   `json:"found"`
		Name      string `json:"name"`
		SKU       string `json:"sku"`
		Image     string `json:"image"`
		Price     int64  `json:"price"`
		Stock     *int32 `json:"stock"`
		Available bool   `json:"available"`
	} `json:"items"`
}

func cartLines(lines ...string) string {
	return `{"items":[` + strings.Join(lines, ",") + `]}`
}

func line(id int64, qty int) string {
	return fmt.Sprintf(`{"variantId":%d,"quantity":%d}`, id, qty)
}

func TestCartValidateAvailable(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	_, _ = createKaos(t, h)
	rec := do(h, "POST", "/api/cart/validate", "", cartLines(line(1, 2), line(2, 10)))
	if rec.Code != 200 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	var got cartResp
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 {
		t.Fatalf("%q", rec.Body.String())
	}
	m := got.Items[0]
	if !m.Found || !m.Available || m.Name != "Kaos Polos" || m.SKU != "KP-M-BLK" || m.Price != 99000 ||
		m.Stock == nil || *m.Stock != 20 || m.Image != "https://res.cloudinary.com/demo/image/upload/a.jpg" {
		t.Errorf("item pertama: %+v", m)
	}
	if xl := got.Items[1]; !xl.Available || xl.Price != 119000 {
		t.Errorf("item kedua: %+v", xl)
	}
}

func TestCartValidateInsufficientStock(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	createKaos(t, h)
	rec := do(h, "POST", "/api/cart/validate", "", cartLines(line(2, 11)))
	var got cartResp
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != 200 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	if it := got.Items[0]; !it.Found || it.Available || it.Stock == nil || *it.Stock != 10 {
		t.Fatalf("stok kurang: %+v", it)
	}
}

func TestCartValidateNotFoundKeepsOrder(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	createKaos(t, h)
	rec := do(h, "POST", "/api/cart/validate", "", cartLines(line(2, 1), line(9999, 1), line(2, 1)))
	if rec.Code != 200 || strings.Contains(rec.Body.String(), `"variantId":9999,"found":true`) {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	var got cartResp
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 3 || got.Items[0].VariantID != 2 || got.Items[1].VariantID != 9999 || got.Items[2].VariantID != 2 {
		t.Fatalf("urutan atau jumlah salah: %q", rec.Body.String())
	}
	if mid := got.Items[1]; mid.Found || mid.Available {
		t.Errorf("tidak ditemukan: %+v", mid)
	}
	if !strings.Contains(rec.Body.String(), `{"variantId":9999,"found":false,"available":false}`) {
		t.Errorf("bentuk respons tidak ditemukan: %q", rec.Body.String())
	}
}

func TestCartValidateLimits(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	createKaos(t, h)
	many := make([]string, 51)
	for i := range many {
		many[i] = line(2, 1)
	}
	bad := map[string]string{
		"51 item":           cartLines(many...),
		"kosong":            `{"items":[]}`,
		"quantity nol":      cartLines(line(2, 0)),
		"quantity 21":       cartLines(line(2, 21)),
		"harga dari client": `{"items":[{"variantId":2,"quantity":1,"price":1}]}`,
	}
	for name, body := range bad {
		if rec := do(h, "POST", "/api/cart/validate", "", body); rec.Code != 400 {
			t.Errorf("%s: %d %q", name, rec.Code, rec.Body.String())
		}
	}
}
