package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/testutil"
)

var testVerifier = auth.Fake{
	"user":  {UserID: "u1", Email: "u@x.id", Name: "U"},
	"admin": {UserID: "a1", Admin: true},
}

func newAPI(t *testing.T) (http.Handler, *pgxpool.Pool) {
	t.Helper()
	pool := testutil.NewDB(t)
	return NewRouter(Deps{Pool: pool, CORSOrigins: []string{"http://localhost:4321"}, Verifier: testVerifier}), pool
}

func do(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCategoriesPublicList(t *testing.T) {
	h, pool := newAPI(t)
	if rec := do(h, "GET", "/api/categories", "", ""); rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"items":[],"total":0}` {
		t.Fatalf("kosong: %d %q", rec.Code, rec.Body.String())
	}
	testutil.MakeCategory(t, pool, "topi")
	testutil.MakeCategory(t, pool, "kaos")
	rec := do(h, "GET", "/api/categories", "", "")
	var got struct {
		Items []categoryJSON
		Total int
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != 200 {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	if got.Total != 2 || got.Items[0].Slug != "kaos" || got.Items[1].Slug != "topi" {
		t.Fatalf("harus urut nama: %+v", got)
	}
}

func TestCategoriesAdminAuth(t *testing.T) {
	h, pool := newAPI(t)
	id := testutil.MakeCategory(t, pool, "kaos")
	body := `{"name":"Baru","slug":"baru"}`
	reqs := [][2]string{{"POST", "/api/admin/categories"}, {"PUT", "/api/admin/categories/1"}, {"DELETE", "/api/admin/categories/1"}}
	for _, r := range reqs {
		if rec := do(h, r[0], r[1], "", body); rec.Code != 401 {
			t.Errorf("%v tanpa token: %d", r, rec.Code)
		}
		if rec := do(h, r[0], r[1], "user", body); rec.Code != 403 {
			t.Errorf("%v user biasa: %d", r, rec.Code)
		}
	}
	rec := do(h, "POST", "/api/admin/categories", "admin", body)
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"slug":"baru"`) {
		t.Fatalf("buat: %d %q", rec.Code, rec.Body.String())
	}
	rec = do(h, "PUT", "/api/admin/categories/"+itoa(id), "admin", `{"name":"Kaos Baru","slug":"kaos-baru"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"Kaos Baru"`) {
		t.Fatalf("ubah: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do(h, "PUT", "/api/admin/categories/9999", "admin", body); rec.Code != 404 {
		t.Errorf("ubah tak ada: %d", rec.Code)
	}
	if rec := do(h, "DELETE", "/api/admin/categories/"+itoa(id), "admin", ""); rec.Code != 204 {
		t.Errorf("hapus: %d", rec.Code)
	}
	for _, p := range []string{"/api/admin/categories/9999", "/api/admin/categories/abc"} {
		if rec := do(h, "DELETE", p, "admin", ""); rec.Code != 404 {
			t.Errorf("hapus %s: %d", p, rec.Code)
		}
	}
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }

func TestCategoriesValidation(t *testing.T) {
	h, pool := newAPI(t)
	testutil.MakeCategory(t, pool, "kaos")
	testutil.MakeCategory(t, pool, "topi")
	for _, body := range []string{
		`{"name":"","slug":"a"}`,
		`{"name":"   ","slug":"a"}`,
		`{"name":"Kaos Polos","slug":"Kaos Polos"}`,
		`{"name":"Kaos","slug":"-kaos"}`,
		`{"name":"Kaos","slug":""}`,
		`{"name":"` + strings.Repeat("a", 101) + `","slug":"a"}`,
		`{"name":"Kaos","slug":"` + strings.Repeat("a", 101) + `"}`,
	} {
		if rec := do(h, "POST", "/api/admin/categories", "admin", body); rec.Code != 400 || errCode(t, rec) != "validation_error" {
			t.Errorf("%s: %d %q", body, rec.Code, rec.Body.String())
		}
	}
	rec := do(h, "POST", "/api/admin/categories", "admin", `{"name":"Kaos","slug":"Kaos Polos"}`)
	if !strings.Contains(rec.Body.String(), "slug: format tidak valid") {
		t.Errorf("pesan: %q", rec.Body.String())
	}
	if rec := do(h, "POST", "/api/admin/categories", "admin", `{"name":"x"`); rec.Code != 400 || errCode(t, rec) != "invalid_json" {
		t.Errorf("json rusak: %d", rec.Code)
	}
	for _, r := range [][2]string{{"POST", "/api/admin/categories"}, {"PUT", "/api/admin/categories/1"}} {
		if rec := do(h, r[0], r[1], "admin", `{"name":"Dua","slug":"topi"}`); rec.Code != 409 || errCode(t, rec) != "slug_taken" {
			t.Errorf("slug ganda %v: %d %q", r, rec.Code, rec.Body.String())
		}
	}
}

func TestCategoryInUse(t *testing.T) {
	h, pool := newAPI(t)
	id := testutil.MakeCategory(t, pool, "kaos")
	_, err := pool.Exec(context.Background(), `INSERT INTO products (name, slug, short_description, description, category_id, weight_grams)
		VALUES ('Kaos Polos', 'kaos-polos', 'Kaos', 'Kaos katun', $1, 200)`, id)
	if err != nil {
		t.Fatal(err)
	}
	if rec := do(h, "DELETE", "/api/admin/categories/"+itoa(id), "admin", ""); rec.Code != 409 || errCode(t, rec) != "category_in_use" {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
}
