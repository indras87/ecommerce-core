package httpapi

import (
	"context"
	"strings"
	"testing"
)

func voucherBody(code, typ string, value int, extra string) string {
	b := `{"code":"` + code + `","type":"` + typ + `","value":` + itoa(int64(value)) +
		`,"startsAt":"2025-01-01T00:00:00Z","endsAt":"2099-01-01T00:00:00Z"`
	if extra != "" {
		b += "," + extra
	}
	return b + "}"
}

func TestVoucherAdminCreateEachType(t *testing.T) {
	h, _ := newAPI(t)
	rec := do(h, "POST", "/api/admin/vouchers", "admin",
		`{"code":"hemat10","type":"percentage","value":10,"maxDiscount":50000,"minSubtotal":0,"startsAt":"2025-01-01T00:00:00Z","endsAt":"2099-01-01T00:00:00Z","usageLimit":null,"perUserLimit":1,"isActive":true}`)
	got := decodeMap(t, rec)
	if rec.Code != 201 || got["code"] != "HEMAT10" || got["maxDiscount"] != float64(50000) || got["usageLimit"] != nil ||
		got["perUserLimit"] != float64(1) || got["usedCount"] != float64(0) || got["isActive"] != true || got["startsAt"] != "2025-01-01T00:00:00Z" {
		t.Fatalf("percentage: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "POST", "/api/admin/vouchers", "admin", voucherBody("POTONG", "fixed", 25000, `"usageLimit":5`)); rec.Code != 201 {
		t.Fatalf("fixed: %d %q", rec.Code, rec.Body.String())
	}
	rec = do(h, "POST", "/api/admin/vouchers", "admin", voucherBody("ONGKIR", "free_shipping", 0, `"maxDiscount":20000`))
	if rec.Code != 201 {
		t.Fatalf("free_shipping: %d %q", rec.Code, rec.Body.String())
	}
	// isActive dihilangkan = aktif
	if got := decodeMap(t, rec); got["isActive"] != true {
		t.Fatalf("isActive default: %v", got["isActive"])
	}
}

func TestVoucherAdminCodeTakenCaseInsensitive(t *testing.T) {
	h, _ := newAPI(t)
	if rec := do(h, "POST", "/api/admin/vouchers", "admin", voucherBody("Hemat", "percentage", 10, "")); rec.Code != 201 {
		t.Fatalf("pertama: %d %q", rec.Code, rec.Body.String())
	}
	rec := do(h, "POST", "/api/admin/vouchers", "admin", voucherBody("HEMAT", "fixed", 1000, ""))
	if rec.Code != 409 || errCode(t, rec) != "code_taken" {
		t.Fatalf("kode ganda: %d %q", rec.Code, rec.Body.String())
	}
}

func TestVoucherAdminValidation(t *testing.T) {
	h, _ := newAPI(t)
	cases := map[string]string{
		"kode pendek":              voucherBody("AB", "fixed", 1000, ""),
		"kode berisi spasi":        voucherBody("HE MAT", "fixed", 1000, ""),
		"kode terlalu panjang":     voucherBody(strings.Repeat("A", 33), "fixed", 1000, ""),
		"tipe tidak dikenal":       voucherBody("ABC", "bogo", 1000, ""),
		"persen 0":                 voucherBody("ABC", "percentage", 0, ""),
		"persen 101":               voucherBody("ABC", "percentage", 101, ""),
		"nominal 0":                voucherBody("ABC", "fixed", 0, ""),
		"nominal terlalu besar":    voucherBody("ABC", "fixed", 100000001, ""),
		"gratis ongkir bernilai":   voucherBody("ABC", "free_shipping", 5, ""),
		"maxDiscount pada nominal": voucherBody("ABC", "fixed", 1000, `"maxDiscount":500`),
		"maxDiscount nol":          voucherBody("ABC", "percentage", 10, `"maxDiscount":0`),
		"minSubtotal negatif":      voucherBody("ABC", "fixed", 1000, `"minSubtotal":-1`),
		"usageLimit nol":           voucherBody("ABC", "fixed", 1000, `"usageLimit":0`),
		"perUserLimit nol":         voucherBody("ABC", "fixed", 1000, `"perUserLimit":0`),
		"usageLimit melebihi int4": voucherBody("ABC", "fixed", 1000, `"usageLimit":3000000000`),
		"startsAt setelah endsAt":  `{"code":"ABC","type":"fixed","value":1000,"startsAt":"2099-01-01T00:00:00Z","endsAt":"2025-01-01T00:00:00Z"}`,
		"tanpa tanggal":            `{"code":"ABC","type":"fixed","value":1000}`,
	}
	for name, body := range cases {
		rec := do(h, "POST", "/api/admin/vouchers", "admin", body)
		if rec.Code != 400 || errCode(t, rec) != "validation_error" {
			t.Errorf("%s: %d %q", name, rec.Code, rec.Body.String())
		}
	}
	if rec := do(h, "POST", "/api/admin/vouchers", "admin", `{"code":"ABC",`); rec.Code != 400 || errCode(t, rec) != "invalid_json" {
		t.Errorf("json rusak: %d", rec.Code)
	}
}

func TestVoucherAdminListGetUpdateDelete(t *testing.T) {
	h, _ := newAPI(t)
	rec := do(h, "POST", "/api/admin/vouchers", "admin", voucherBody("HEMAT10", "percentage", 10, ""))
	id := itoa(int64(decodeMap(t, rec)["id"].(float64)))

	rec = do(h, "GET", "/api/admin/vouchers", "admin", "")
	if page := decodeMap(t, rec); rec.Code != 200 || page["total"] != float64(1) || len(page["items"].([]any)) != 1 {
		t.Fatalf("list: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "GET", "/api/admin/vouchers/"+id, "admin", ""); rec.Code != 200 || decodeMap(t, rec)["code"] != "HEMAT10" {
		t.Fatalf("get: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "GET", "/api/admin/vouchers/9999", "admin", ""); rec.Code != 404 {
		t.Fatalf("get tak ada: %d", rec.Code)
	}

	upd := `{"type":"fixed","value":15000,"startsAt":"2025-01-01T00:00:00Z","endsAt":"2099-01-01T00:00:00Z","isActive":false}`
	rec = do(h, "PUT", "/api/admin/vouchers/"+id, "admin", upd)
	got := decodeMap(t, rec)
	if rec.Code != 200 || got["code"] != "HEMAT10" || got["type"] != "fixed" || got["value"] != float64(15000) || got["isActive"] != false {
		t.Fatalf("update: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "PUT", "/api/admin/vouchers/"+id, "admin", `{"code":"BARU",`+upd[1:]); rec.Code != 400 || errCode(t, rec) != "invalid_json" {
		t.Fatalf("kode tidak boleh diubah: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "PUT", "/api/admin/vouchers/"+id, "admin", `{"type":"percentage","value":0,"startsAt":"2025-01-01T00:00:00Z","endsAt":"2099-01-01T00:00:00Z"}`); rec.Code != 400 {
		t.Fatalf("update tidak valid: %d", rec.Code)
	}
	if rec := do(h, "PUT", "/api/admin/vouchers/9999", "admin", upd); rec.Code != 404 {
		t.Fatalf("update tak ada: %d", rec.Code)
	}

	if rec := do(h, "DELETE", "/api/admin/vouchers/"+id, "admin", ""); rec.Code != 204 {
		t.Fatalf("hapus: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "DELETE", "/api/admin/vouchers/"+id, "admin", ""); rec.Code != 404 {
		t.Fatalf("hapus lagi: %d", rec.Code)
	}
}

func TestVoucherUsedCountAndDeleteInUse(t *testing.T) {
	h, pool := newAPI(t)
	rec := do(h, "POST", "/api/admin/vouchers", "admin", voucherBody("PAKAI", "percentage", 10, ""))
	id := int64(decodeMap(t, rec)["id"].(float64))
	ctx := context.Background()
	var o1, o2 int64
	for _, o := range []*int64{&o1, &o2} {
		if err := pool.QueryRow(ctx, `INSERT INTO orders (user_id, customer_email, status, recipient_name, phone, address, district, city,
			province, postal_code, shipping_courier, shipping_service, subtotal, shipping_cost, total)
			VALUES ('u1', 'u@x.id', 'pending_payment', 'Budi Santoso', '081234567890', 'Jl. Merdeka 1', 'Menteng', 'Jakarta Pusat',
			'DKI Jakarta', '10310', 'DUMMY', 'REG', 100000, 10000, 110000) RETURNING id`).Scan(o); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO voucher_redemptions (voucher_id, order_id, user_id, discount_amount) VALUES ($1, $2, 'u1', 1000)`, id, *o); err != nil {
			t.Fatal(err)
		}
	}
	// satu redemption dilepas: usedCount hanya menghitung yang aktif
	if _, err := pool.Exec(ctx, `UPDATE voucher_redemptions SET released_at = now() WHERE order_id = $1`, o2); err != nil {
		t.Fatal(err)
	}
	rec = do(h, "GET", "/api/admin/vouchers/"+itoa(id), "admin", "")
	if got := decodeMap(t, rec); got["usedCount"] != float64(1) {
		t.Fatalf("usedCount: %v", got["usedCount"])
	}
	rec = do(h, "GET", "/api/admin/vouchers", "admin", "")
	if items := decodeMap(t, rec)["items"].([]any); items[0].(map[string]any)["usedCount"] != float64(1) {
		t.Fatalf("usedCount di daftar: %v", items[0])
	}
	rec = do(h, "DELETE", "/api/admin/vouchers/"+itoa(id), "admin", "")
	if rec.Code != 409 || errCode(t, rec) != "voucher_in_use" {
		t.Fatalf("hapus terpakai: %d %q", rec.Code, rec.Body.String())
	}
	// Voucher yang semua redemption-nya sudah dilepas tetap dianggap pernah dipakai.
	if _, err := pool.Exec(ctx, `UPDATE voucher_redemptions SET released_at = now()`); err != nil {
		t.Fatal(err)
	}
	if rec := do(h, "DELETE", "/api/admin/vouchers/"+itoa(id), "admin", ""); rec.Code != 409 {
		t.Fatalf("hapus setelah dilepas: %d", rec.Code)
	}
}

func TestVoucherAdminRequiresAdmin(t *testing.T) {
	h, _ := newAPI(t)
	routes := [][2]string{{"GET", "/api/admin/vouchers"}, {"GET", "/api/admin/vouchers/1"}, {"POST", "/api/admin/vouchers"},
		{"PUT", "/api/admin/vouchers/1"}, {"DELETE", "/api/admin/vouchers/1"}}
	for _, r := range routes {
		if rec := do(h, r[0], r[1], "", `{}`); rec.Code != 401 {
			t.Errorf("%s %s tanpa token: %d", r[0], r[1], rec.Code)
		}
		if rec := do(h, r[0], r[1], "user", `{}`); rec.Code != 403 {
			t.Errorf("%s %s user biasa: %d", r[0], r[1], rec.Code)
		}
	}
}
