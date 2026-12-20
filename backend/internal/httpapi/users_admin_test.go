package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"ecommerce-core/backend/internal/auth"
)

const newUserBody = `{"firstName":"Budi","lastName":"Santoso","username":"budi_s","emailAddress":["budi@example.com"],"password":"rahasia123"}`

func newUsersEnv() (http.Handler, *auth.FakeDirectory) {
	dir := &auth.FakeDirectory{}
	verifier := auth.Fake{"user": {UserID: "u1"}, "admin": {UserID: "user_admin", Admin: true}}
	return NewRouter(Deps{Verifier: verifier, Users: dir}), dir
}

func TestUsersAdminCRUD(t *testing.T) {
	h, dir := newUsersEnv()
	for _, tc := range []struct{ method, path string }{{"GET", "/api/admin/users"}, {"GET", "/api/admin/users/x"}, {"POST", "/api/admin/users"}, {"DELETE", "/api/admin/users/x"}} {
		if rec := do(h, tc.method, tc.path, "", "{}"); rec.Code != 401 {
			t.Errorf("%s %s tanpa token: %d", tc.method, tc.path, rec.Code)
		}
		if rec := do(h, tc.method, tc.path, "user", "{}"); rec.Code != 403 {
			t.Errorf("%s %s pelanggan: %d", tc.method, tc.path, rec.Code)
		}
	}

	rec := do(h, "POST", "/api/admin/users", "admin", newUserBody)
	if rec.Code != 201 {
		t.Fatalf("buat: %d %s", rec.Code, rec.Body.String())
	}
	created := decodeMap(t, rec)
	id, _ := created["id"].(string)
	if id == "" || created["email"] != "budi@example.com" || created["username"] != "budi_s" || created["admin"] != false {
		t.Fatalf("respons buat: %v", created)
	}
	if rec := do(h, "POST", "/api/admin/users", "admin", newUserBody); rec.Code != 400 || !strings.Contains(rec.Body.String(), "user_rejected") {
		t.Errorf("email ganda: %d %s", rec.Code, rec.Body.String())
	}

	dir.Add(auth.User{FirstName: "Sari", LastName: "Dewi", Username: "sari", Email: "sari@example.com"})
	rec = do(h, "GET", "/api/admin/users?limit=1&offset=0", "admin", "")
	list := decodeMap(t, rec)
	if rec.Code != 200 || list["total"] != float64(2) || len(list["items"].([]any)) != 1 {
		t.Fatalf("daftar: %d %v", rec.Code, list)
	}
	if rec := do(h, "GET", "/api/admin/users?limit=0", "admin", ""); rec.Code != 400 {
		t.Errorf("limit 0: %d", rec.Code)
	}

	if rec := do(h, "GET", "/api/admin/users/"+id, "admin", ""); rec.Code != 200 || decodeMap(t, rec)["id"] != id {
		t.Errorf("detail: %d", rec.Code)
	}
	if rec := do(h, "GET", "/api/admin/users/user_tidak_ada", "admin", ""); rec.Code != 404 {
		t.Errorf("detail tak ada: %d", rec.Code)
	}
	if rec := do(h, "GET", "/api/admin/users/a%2F..%2Fb", "admin", ""); rec.Code != 404 {
		t.Errorf("id berkarakter aneh: %d", rec.Code)
	}

	if rec := do(h, "DELETE", "/api/admin/users/"+id, "admin", ""); rec.Code != 204 {
		t.Errorf("hapus: %d", rec.Code)
	}
	if rec := do(h, "DELETE", "/api/admin/users/"+id, "admin", ""); rec.Code != 404 {
		t.Errorf("hapus dua kali: %d", rec.Code)
	}
}

func TestUsersValidation(t *testing.T) {
	h, _ := newUsersEnv()
	long := strings.Repeat("a", 51)
	for name, body := range map[string]string{
		"nama pendek":      `{"firstName":"B","lastName":"Santoso","username":"budi_s","emailAddress":["b@example.com"],"password":"rahasia123"}`,
		"nama panjang":     `{"firstName":"` + long + `","lastName":"Santoso","username":"budi_s","emailAddress":["b@example.com"],"password":"rahasia123"}`,
		"username NUL":     `{"firstName":"Budi","lastName":"Santoso","username":"bu\u0000di","emailAddress":["b@example.com"],"password":"rahasia123"}`,
		"password pendek":  `{"firstName":"Budi","lastName":"Santoso","username":"budi_s","emailAddress":["b@example.com"],"password":"1234567"}`,
		"password panjang": `{"firstName":"Budi","lastName":"Santoso","username":"budi_s","emailAddress":["b@example.com"],"password":"` + long + `"}`,
		"tanpa email":      `{"firstName":"Budi","lastName":"Santoso","username":"budi_s","emailAddress":[],"password":"rahasia123"}`,
		"email salah":      `{"firstName":"Budi","lastName":"Santoso","username":"budi_s","emailAddress":["bukan-email"],"password":"rahasia123"}`,
		"email nama":       `{"firstName":"Budi","lastName":"Santoso","username":"budi_s","emailAddress":["Budi <b@example.com>"],"password":"rahasia123"}`,
		"bukan JSON":       `{`,
	} {
		if rec := do(h, "POST", "/api/admin/users", "admin", body); rec.Code != 400 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
}

func TestUsersCannotDeleteSelf(t *testing.T) {
	h, dir := newUsersEnv()
	dir.Add(auth.User{ID: "user_admin", Username: "admin", Admin: true})
	rec := do(h, "DELETE", "/api/admin/users/user_admin", "admin", "")
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "cannot_delete_self") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if _, err := dir.Get(context.Background(), "user_admin"); err != nil {
		t.Error("admin terhapus")
	}
}

func TestUsersPasswordNotReturned(t *testing.T) {
	h, _ := newUsersEnv()
	rec := do(h, "POST", "/api/admin/users", "admin", newUserBody)
	if rec.Code != 201 || strings.Contains(strings.ToLower(rec.Body.String()), "password") || strings.Contains(rec.Body.String(), "rahasia123") {
		t.Fatalf("respons buat: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(h, "GET", "/api/admin/users", "admin", ""); strings.Contains(rec.Body.String(), "rahasia123") || strings.Contains(strings.ToLower(rec.Body.String()), "password") {
		t.Errorf("daftar: %s", rec.Body.String())
	}
}

func TestUsersDirectoryFailureIs502(t *testing.T) {
	dir := &auth.FakeDirectory{CreateErr: http.ErrHandlerTimeout}
	h := NewRouter(Deps{Verifier: auth.Fake{"admin": {UserID: "a", Admin: true}}, Users: dir})
	rec := do(h, "POST", "/api/admin/users", "admin", newUserBody)
	if rec.Code != 502 || strings.Contains(rec.Body.String(), "timeout") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
