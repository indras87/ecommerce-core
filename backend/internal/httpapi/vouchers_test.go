package httpapi

import (
	"context"
	"net/http"
	"testing"
	"time"

	"ecommerce-core/backend/internal/testutil"
)

func TestVoucherCheckPreview(t *testing.T) {
	h, pool := newAPI(t)
	v1 := testutil.MakeVariant(t, pool, testutil.VariantOpts{Price: 99000, Stock: 0})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "HEMAT10"})
	body := `{"code":"hemat10","items":[{"variantId":` + itoa(v1) + `,"quantity":2}],"shippingCost":15000}`

	rec := do(h, "POST", "/api/vouchers/check", "user", body)
	got := decodeMap(t, rec)
	if rec.Code != 200 || got["code"] != "HEMAT10" || got["type"] != "percentage" || got["subtotal"] != float64(198000) ||
		got["itemDiscount"] != float64(19800) || got["shippingDiscount"] != float64(0) {
		t.Fatalf("preview: %d %q", rec.Code, rec.Body.String())
	}
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM voucher_redemptions`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("preview tidak boleh mencatat pemakaian: %d %v", n, err)
	}
}

func TestVoucherCheckErrors(t *testing.T) {
	h, pool := newAPI(t)
	v1 := testutil.MakeVariant(t, pool, testutil.VariantOpts{Price: 50000})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "MIN", MinSubtotal: 500000})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "MATI", Inactive: true})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "LAMA", StartsAt: time.Now().Add(-48 * time.Hour), EndsAt: time.Now().Add(-24 * time.Hour)})
	item := `[{"variantId":` + itoa(v1) + `,"quantity":1}]`

	cases := []struct {
		name, body string
		status     int
		code       string
	}{
		{"minimum belanja", `{"code":"MIN","items":` + item + `}`, 422, "voucher_min_subtotal"},
		{"tidak aktif", `{"code":"MATI","items":` + item + `}`, 422, "voucher_inactive"},
		{"kedaluwarsa", `{"code":"LAMA","items":` + item + `}`, 422, "voucher_expired"},
		{"tidak ditemukan", `{"code":"TIDAKADA","items":` + item + `}`, 422, "voucher_not_found"},
		{"varian tidak ada", `{"code":"MIN","items":[{"variantId":9999,"quantity":1}]}`, 400, "variant_not_found"},
		{"kode pendek", `{"code":"ab","items":` + item + `}`, 400, "validation_error"},
		{"tanpa item", `{"code":"MIN","items":[]}`, 400, "validation_error"},
		{"quantity nol", `{"code":"MIN","items":[{"variantId":1,"quantity":0}]}`, 400, "validation_error"},
		{"ongkir negatif", `{"code":"MIN","items":` + item + `,"shippingCost":-1}`, 400, "validation_error"},
		{"field tak dikenal", `{"code":"MIN","items":` + item + `,"price":1}`, 400, "invalid_json"},
	}
	for _, c := range cases {
		rec := do(h, "POST", "/api/vouchers/check", "user", c.body)
		if rec.Code != c.status || errCode(t, rec) != c.code {
			t.Errorf("%s: %d %q", c.name, rec.Code, rec.Body.String())
		}
	}
}

func TestVoucherCheckRequiresLogin(t *testing.T) {
	h, _ := newAPI(t)
	if rec := do(h, "POST", "/api/vouchers/check", "", `{}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token: %d", rec.Code)
	}
}

func TestVoucherCheckPerUserLimitUsesLoggedInUser(t *testing.T) {
	h, pool := newAPI(t)
	v1 := testutil.MakeVariant(t, pool, testutil.VariantOpts{Price: 50000})
	vid := testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "SEKALI", PerUserLimit: 1})
	orderID := testutil.MakeOrderRow(t, pool, "u1") // "u1" adalah user dari token "user"
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO voucher_redemptions (voucher_id, order_id, user_id, discount_amount) VALUES ($1, $2, 'u1', 5000)`, vid, orderID); err != nil {
		t.Fatal(err)
	}
	rec := do(h, "POST", "/api/vouchers/check", "user", `{"code":"SEKALI","items":[{"variantId":`+itoa(v1)+`,"quantity":1}]}`)
	if rec.Code != 422 || errCode(t, rec) != "voucher_user_limit" {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
}
