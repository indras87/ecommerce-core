package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/testutil"
)

func TestAuditLabelsCoverAllRoutes(t *testing.T) {
	for _, r := range routes {
		if r.access == admin && r.method != "GET" && auditLabels[r.method+" "+r.path] == "" {
			t.Errorf("tanpa label: %s %s", r.method, r.path)
		}
	}
}

func TestAuditRecords(t *testing.T) {
	pool := testutil.NewDB(t)
	h := NewRouter(Deps{Pool: pool, Audit: true, Users: &auth.FakeDirectory{}, Verifier: auth.Fake{"admin": {UserID: "a1", Email: "bos@toko.id", Admin: true}}})
	if rec := do(h, "POST", "/api/admin/categories", "admin", `{"name":"Kaos","slug":"kaos"}`); rec.Code != 201 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	do(h, "POST", "/api/admin/categories", "admin", `{"name":"","slug":"x"}`) // 400
	do(h, "DELETE", "/api/admin/categories/999", "admin", "")                 // 404
	do(h, "GET", "/api/admin/products", "admin", "")
	rec := do(h, "POST", "/api/admin/users", "admin", `{"firstName":"Ab","lastName":"Cd","username":"abcd","emailAddress":["a@x.id"],"password":"rahasia-sekali"}`)
	if rec.Code != 201 {
		t.Fatal("isi permintaan harus sampai utuh:", rec.Code, rec.Body.String())
	}
	list := do(h, "GET", "/api/admin/audit", "admin", "")
	body := list.Body.String()
	if list.Code != http.StatusOK || decodeMap(t, list)["total"] != float64(2) || strings.Contains(body, "rahasia-sekali") ||
		!strings.Contains(body, "Membuat kategori") || !strings.Contains(body, "bos@toko.id") || !strings.Contains(body, `"slug":"kaos"`) {
		t.Errorf("%d %s", list.Code, body)
	}
}

func TestAuditFailureDoesNotBlock(t *testing.T) {
	pool := testutil.NewDB(t)
	h := NewRouter(Deps{Pool: pool, Audit: true, Verifier: testVerifier})
	if _, err := pool.Exec(t.Context(), `ALTER TABLE admin_audit RENAME TO admin_audit_x`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `ALTER TABLE admin_audit_x RENAME TO admin_audit`) })
	if rec := do(h, "POST", "/api/admin/categories", "admin", `{"name":"Kaos","slug":"kaos"}`); rec.Code != 201 {
		t.Errorf("%d", rec.Code)
	}
}
