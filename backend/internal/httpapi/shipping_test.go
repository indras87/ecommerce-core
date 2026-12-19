package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/testutil"
)

const validAddr = `{"recipientName":"Budi Santoso","phone":"081234567890","address":"Jl. Merdeka No. 1","district":"Coblong","city":"Bandung","province":"Jawa Barat","postalCode":"40132"}`

func TestShippingRatesWeightFromDatabase(t *testing.T) {
	pool := testutil.NewDB(t)
	fake := &shipping.Fake{}
	origin := shipping.Origin{City: "Bandung", PostalCode: "40111"}
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, Shipping: fake, StoreOrigin: origin})

	p1 := testutil.MakeProduct(t, pool, 0)
	p2 := testutil.MakeProduct(t, pool, 0)
	if _, err := pool.Exec(context.Background(), `UPDATE products SET weight_grams = 300 WHERE id = $1`, p1); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), `UPDATE products SET weight_grams = 450 WHERE id = $1`, p2); err != nil {
		t.Fatal(err)
	}
	v1 := testutil.MakeVariant(t, pool, testutil.VariantOpts{ProductID: p1, Price: 50000})
	v2 := testutil.MakeVariant(t, pool, testutil.VariantOpts{ProductID: p2, Price: 70000})

	// v1 muncul dua kali (1+2) dan dijumlahkan; "weightGrams" dari client tidak dikenal dan ditolak.
	body := `{"address":` + validAddr + `,"items":[{"variantId":` + itoa(v1) + `,"quantity":1},{"variantId":` + itoa(v2) + `,"quantity":2},{"variantId":` + itoa(v1) + `,"quantity":2}]}`
	rec := do(h, "POST", "/api/shipping/rates", "user", body)
	got := decodeMap(t, rec)
	rates, _ := got["rates"].([]any)
	if rec.Code != 200 || len(rates) != 1 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	first := rates[0].(map[string]any)
	if first["courier"] != "FAKE" || first["service"] != "REG" || first["price"] != float64(15000) || first["estimatedDays"] != "2-3" {
		t.Fatalf("rate: %v", first)
	}
	// 300×(1+2) + 450×2 = 1800
	req := fake.LastRateRequest()
	if req.WeightGrams != 1800 || req.Origin != origin || req.Destination.PostalCode != "40132" || len(req.Items) != 2 {
		t.Fatalf("request ke provider: %+v", req)
	}
	for _, it := range req.Items {
		if it.WeightGrams == 300 && it.Quantity != 3 {
			t.Errorf("varian ganda harus dijumlahkan: %+v", it)
		}
	}

	rec = do(h, "POST", "/api/shipping/rates", "user", `{"address":`+validAddr+`,"weightGrams":1,"items":[{"variantId":`+itoa(v1)+`,"quantity":1}]}`)
	if rec.Code != 400 || errCode(t, rec) != "invalid_json" {
		t.Fatalf("berat dari client harus ditolak: %d %q", rec.Code, rec.Body.String())
	}
}

func TestShippingRatesValidation(t *testing.T) {
	pool := testutil.NewDB(t)
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, Shipping: &shipping.Fake{}})
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{})
	items := `[{"variantId":` + itoa(v) + `,"quantity":1}]`

	cases := []struct {
		name, body string
		status     int
		code       string
	}{
		{"telepon salah", `{"address":{"recipientName":"Budi","phone":"12345","address":"Jl. Merdeka 1","district":"Coblong","city":"Bandung","province":"Jawa Barat","postalCode":"40132"},"items":` + items + `}`, 400, "validation_error"},
		{"kode pos salah", `{"address":{"recipientName":"Budi","phone":"0812345678","address":"Jl. Merdeka 1","district":"Coblong","city":"Bandung","province":"Jawa Barat","postalCode":"123"},"items":` + items + `}`, 400, "validation_error"},
		{"tanpa item", `{"address":` + validAddr + `,"items":[]}`, 400, "validation_error"},
		{"quantity nol", `{"address":` + validAddr + `,"items":[{"variantId":1,"quantity":0}]}`, 400, "validation_error"},
		{"quantity 21", `{"address":` + validAddr + `,"items":[{"variantId":` + itoa(v) + `,"quantity":21}]}`, 400, "validation_error"},
		{"51 item", `{"address":` + validAddr + `,"items":[` + strings.TrimSuffix(strings.Repeat(`{"variantId":`+itoa(v)+`,"quantity":1},`, 51), ",") + `]}`, 400, "validation_error"},
		{"variantId nol", `{"address":` + validAddr + `,"items":[{"variantId":0,"quantity":1}]}`, 400, "validation_error"},
		{"varian tidak ada", `{"address":` + validAddr + `,"items":[{"variantId":999999,"quantity":1}]}`, 400, "variant_not_found"},
		{"sebagian varian tidak ada", `{"address":` + validAddr + `,"items":[{"variantId":` + itoa(v) + `,"quantity":1},{"variantId":999999,"quantity":1}]}`, 400, "variant_not_found"},
		{"bukan json", `nope`, 400, "invalid_json"},
	}
	for _, field := range []string{"recipientName", "address", "district"} {
		bad := strings.Replace(validAddr, `"`+field+`":"`, `"`+field+`":"x\u0000`, 1)
		cases = append(cases, struct {
			name, body string
			status     int
			code       string
		}{"NUL di " + field, `{"address":` + bad + `,"items":` + items + `}`, 400, "validation_error"})
	}
	for _, c := range cases {
		rec := do(h, "POST", "/api/shipping/rates", "user", c.body)
		if rec.Code != c.status || errCode(t, rec) != c.code {
			t.Errorf("%s: %d %q", c.name, rec.Code, rec.Body.String())
		}
	}
}

func TestShippingRatesRequiresLogin(t *testing.T) {
	pool := testutil.NewDB(t)
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, Shipping: &shipping.Fake{}})
	if rec := do(h, "POST", "/api/shipping/rates", "", `{}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token: %d", rec.Code)
	}
}

func TestShippingRatesProviderError(t *testing.T) {
	pool := testutil.NewDB(t)
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, Shipping: &shipping.Fake{Err: errors.New("timeout upstream")}})
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{})
	rec := do(h, "POST", "/api/shipping/rates", "user", `{"address":`+validAddr+`,"items":[{"variantId":`+itoa(v)+`,"quantity":1}]}`)
	if rec.Code != 502 || errCode(t, rec) != "shipping_provider_error" {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); strings.Contains(got, "timeout upstream") {
		t.Fatalf("detail provider tidak boleh bocor: %q", got)
	}
}
