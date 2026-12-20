package httpapi

import (
	"strings"
	"testing"
)

func adminReturn(id int64, suffix string) string { return "/api/admin/returns/" + itoa(id) + suffix }

func TestReturnsAdminOnly(t *testing.T) {
	e := newReturnsEnv(t)
	id, _, _ := e.submitted(t)
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/admin/returns", ""}, {"GET", adminReturn(id, ""), ""},
		{"POST", adminReturn(id, "/approve"), `{}`}, {"POST", adminReturn(id, "/reject"), `{"note":"Foto tidak sesuai"}`},
	} {
		if rec := do(e.h, c.method, c.path, "", c.body); rec.Code != 401 {
			t.Errorf("%s %s tanpa token: %d", c.method, c.path, rec.Code)
		}
		if rec := do(e.h, c.method, c.path, "user", c.body); rec.Code != 403 {
			t.Errorf("%s %s user biasa: %d", c.method, c.path, rec.Code)
		}
	}
	if one[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "requested" {
		t.Error("status tidak boleh berubah")
	}
}

func TestReturnsAdminListFilter(t *testing.T) {
	e := newReturnsEnv(t)
	id1, _, _ := e.submitted(t)
	id2, _, _ := e.submitted(t)
	e.exec(t, `UPDATE return_requests SET status='approved' WHERE id=$1`, id2)
	rec := do(e.h, "GET", "/api/admin/returns", "admin", "")
	m := decodeMap(t, rec)
	if rec.Code != 200 || m["total"] != float64(2) {
		t.Fatalf("%d %v", rec.Code, m)
	}
	it := m["items"].([]any)[0].(map[string]any)
	if it["id"] != float64(id2) || it["customerEmail"] != "u@x.id" || it["orderId"] == nil || it["reason"] != "damaged" || it["createdAt"] == nil {
		t.Errorf("item: %v", it)
	}
	m = decodeMap(t, do(e.h, "GET", "/api/admin/returns?status=requested", "admin", ""))
	if m["total"] != float64(1) || m["items"].([]any)[0].(map[string]any)["id"] != float64(id1) {
		t.Errorf("filter requested: %v", m)
	}
	for _, bad := range []string{"status=bogus", "status=%00", "limit=0"} {
		if rec := do(e.h, "GET", "/api/admin/returns?"+bad, "admin", ""); rec.Code != 400 {
			t.Errorf("%s: %d", bad, rec.Code)
		}
	}
}

func TestReturnsAdminDetailSuggestedRefund(t *testing.T) {
	e := newReturnsEnv(t)
	id, orderID, _ := e.submitted(t) // retur 1 unit item pertama (harga 100000); subtotal 400000
	e.exec(t, `UPDATE orders SET item_discount=40000, total=370000 WHERE id=$1`, orderID)
	rec := do(e.h, "GET", adminReturn(id, ""), "admin", "")
	d := decodeMap(t, rec)
	if rec.Code != 200 || d["suggestedRefund"] != float64(90000) || d["customerEmail"] != "u@x.id" || d["description"] == nil {
		t.Fatalf("%d %v", rec.Code, d)
	}
	o := d["order"].(map[string]any)
	if o["total"] != float64(370000) || o["subtotal"] != float64(400000) || o["itemDiscount"] != float64(40000) || o["refundableAmount"] != float64(370000) {
		t.Errorf("order: %v", o)
	}
	if rec := do(e.h, "GET", adminReturn(999999, ""), "admin", ""); rec.Code != 404 {
		t.Errorf("tidak ada: %d", rec.Code)
	}
}

func TestReturnsAdminApproveReject(t *testing.T) {
	e := newReturnsEnv(t)
	id, orderID, _ := e.submitted(t)
	mails := len(e.mail.Messages())
	if rec := do(e.h, "POST", adminReturn(id, "/reject"), "admin", `{}`); rec.Code != 400 || errCode(t, rec) != "validation_error" {
		t.Fatalf("reject tanpa catatan: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(e.h, "POST", adminReturn(id, "/reject"), "admin", `{"note":"ab"}`); rec.Code != 400 {
		t.Fatalf("reject catatan pendek: %d", rec.Code)
	}
	rec := do(e.h, "POST", adminReturn(id, "/approve"), "admin", `{"note":"Silakan kirim barang"}`)
	if m := decodeMap(t, rec); rec.Code != 200 || m["status"] != "approved" || m["id"] != float64(id) {
		t.Fatalf("approve: %d %v", rec.Code, m)
	}
	if len(e.mail.Messages()) != mails+1 {
		t.Error("email approve")
	}
	if rec := do(e.h, "POST", adminReturn(id, "/approve"), "admin", `{}`); rec.Code != 409 || errCode(t, rec) != "invalid_return_state" {
		t.Errorf("approve dari approved: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(e.h, "POST", adminReturn(id, "/reject"), "admin", `{"note":"Foto tidak sesuai"}`); rec.Code != 409 {
		t.Errorf("reject dari approved: %d", rec.Code)
	}
	// catatan terlihat oleh pelanggan, id admin tidak
	d := decodeMap(t, do(e.h, "GET", "/api/returns/"+itoa(id), "user", ""))
	if d["adminNote"] != "Silakan kirim barang" {
		t.Errorf("adminNote: %v", d["adminNote"])
	}
	ov := do(e.h, "GET", "/api/orders/"+itoa(orderID), "user", "").Body.String()
	if strings.Contains(ov, "adminUserId") || !strings.Contains(ov, "return_approved") {
		t.Errorf("timeline pelanggan: %s", ov)
	}

	id2, _, _ := e.submitted(t)
	if rec := do(e.h, "POST", adminReturn(id2, "/approve"), "admin", ``); rec.Code != 200 {
		t.Errorf("approve tanpa body: %d %s", rec.Code, rec.Body.String())
	}
	id3, _, _ := e.submitted(t)
	rec = do(e.h, "POST", adminReturn(id3, "/reject"), "admin", `{"note":"Foto tidak sesuai"}`)
	if m := decodeMap(t, rec); rec.Code != 200 || m["status"] != "rejected" {
		t.Errorf("reject: %d %v", rec.Code, m)
	}
	if rec := do(e.h, "POST", adminReturn(999999, "/approve"), "admin", `{}`); rec.Code != 404 {
		t.Errorf("tidak ada: %d", rec.Code)
	}
}
