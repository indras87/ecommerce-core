package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"ecommerce-core/backend/internal/testutil"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	return NewRouter(Deps{Pool: testutil.NewDB(t), CORSOrigins: []string{"http://localhost:4321"}})
}

func errCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct{ Code, Message string } `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("bukan JSON error: %q", rec.Body.String())
	}
	return body.Error.Code
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestRouter(t).ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestNotFoundJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestRouter(t).ServeHTTP(rec, httptest.NewRequest("GET", "/tidak-ada", nil))
	if rec.Code != 404 || errCode(t, rec) != "not_found" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	newTestRouter(t).ServeHTTP(rec, httptest.NewRequest("POST", "/health", nil))
	if rec.Code != 405 || errCode(t, rec) != "method_not_allowed" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestParsePage(t *testing.T) {
	tests := []struct {
		q             string
		limit, offset int
		bad           bool
	}{
		{"", 20, 0, false},
		{"limit=100&offset=5", 100, 5, false},
		{"limit=101", 0, 0, true},
		{"limit=0", 0, 0, true},
		{"limit=abc", 0, 0, true},
		{"offset=-1", 0, 0, true},
		{"offset=2147483647", 20, 2147483647, false},
		{"offset=2147483648", 0, 0, true},
		{"offset=4294967296", 0, 0, true},
	}
	for _, tt := range tests {
		l, o, err := ParsePage(httptest.NewRequest("GET", "/?"+tt.q, nil))
		if tt.bad {
			if err == nil {
				t.Errorf("%q harus error", tt.q)
			}
			continue
		}
		if err != nil || l != tt.limit || o != tt.offset {
			t.Errorf("%q: got %d %d %v", tt.q, l, o, err)
		}
	}
}

func TestPageItemsNeverNull(t *testing.T) {
	b, _ := json.Marshal(NewPage[int](nil, 0))
	if string(b) != `{"items":[],"total":0}` {
		t.Fatal(string(b))
	}
}

func TestDecodeJSONRejectsUnknownField(t *testing.T) {
	var dst struct{ A int }
	rec := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"a":1,"b":2}`))
	if err := DecodeJSON(rec, r, &dst); err == nil {
		t.Fatal("field tak dikenal harus ditolak")
	}
	r = httptest.NewRequest("POST", "/", strings.NewReader(`{"a":1}`))
	if err := DecodeJSON(rec, r, &dst); err != nil || dst.A != 1 {
		t.Fatalf("got %v %v", err, dst)
	}
}

func TestRecoverer(t *testing.T) {
	r := chi.NewRouter()
	r.Use(recoverer)
	r.Get("/boom", func(http.ResponseWriter, *http.Request) { panic("boom") })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/boom", nil))
	if rec.Code != 500 || errCode(t, rec) != "internal_error" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestCORS(t *testing.T) {
	h := newTestRouter(t)
	for origin, want := range map[string]string{"http://localhost:4321": "http://localhost:4321", "http://evil.example": ""} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/health", nil)
		req.Header.Set("Origin", origin)
		h.ServeHTTP(rec, req)
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("origin %s: got %q want %q", origin, got, want)
		}
	}
}
