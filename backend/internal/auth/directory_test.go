package auth_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clerk/clerk-sdk-go/v2"

	"ecommerce-core/backend/internal/auth"
)

// fakeClerkAPI menjawab API Clerk dengan JSON tetap dan merekam request terakhir.
func fakeClerkAPI(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(handler)
	url, key := srv.URL, "sk_test_x"
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{URL: &url, Key: &key}))
	t.Cleanup(func() {
		srv.Close()
		clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{}))
	})
}

const clerkUser = `{"object":"user","id":"user_1","first_name":"Budi","last_name":"Santoso","username":"budi_s",
 "primary_email_address_id":"idn_2","created_at":1735689600000,"public_metadata":{"role":"admin"},
 "email_addresses":[{"id":"idn_1","email_address":"lama@example.com"},{"id":"idn_2","email_address":"budi@example.com"}]}`

func TestClerkDirectoryMapsUsers(t *testing.T) {
	var gotPath, gotQuery, gotBody string
	fakeClerkAPI(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/users" && r.Method == "GET" {
			gotQuery = r.URL.RawQuery
		}
		gotPath, gotBody = r.URL.Path, string(b)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == "GET" && r.URL.Path == "/users": // API Clerk mengembalikan array; total dari /users/count
			_, _ = w.Write([]byte(`[` + clerkUser + `]`))
		case r.Method == "GET" && r.URL.Path == "/users/count":
			_, _ = w.Write([]byte(`{"object":"total_count","total_count":42}`))
		case r.Method == "GET" && r.URL.Path == "/users/user_1":
			_, _ = w.Write([]byte(clerkUser))
		case r.Method == "POST" && r.URL.Path == "/users":
			_, _ = w.Write([]byte(clerkUser))
		case r.Method == "DELETE" && r.URL.Path == "/users/user_1":
			_, _ = w.Write([]byte(`{"object":"user","id":"user_1","deleted":true}`))
		default:
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"errors":[{"code":"resource_not_found","message":"not found"}]}`))
		}
	})
	d := auth.NewClerkDirectory()
	ctx := context.Background()

	users, total, err := d.List(ctx, 10, 20)
	if err != nil || total != 42 || len(users) != 1 {
		t.Fatalf("List: %v %d %v", users, total, err)
	}
	if !strings.Contains(gotQuery, "limit=10") || !strings.Contains(gotQuery, "offset=20") || !strings.Contains(gotQuery, "order_by=-created_at") {
		t.Errorf("query: %s", gotQuery)
	}
	u := users[0]
	if u.ID != "user_1" || u.FirstName != "Budi" || u.LastName != "Santoso" || u.Username != "budi_s" || u.Email != "budi@example.com" || !u.Admin || u.CreatedAt.Year() != 2025 {
		t.Errorf("pemetaan user: %+v", u)
	}

	if got, err := d.Get(ctx, "user_1"); err != nil || got.Email != "budi@example.com" {
		t.Errorf("Get: %+v %v", got, err)
	}
	if _, err := d.Get(ctx, "user_404"); !errors.Is(err, auth.ErrUserNotFound) {
		t.Errorf("Get tidak ada: %v", err)
	}
	if _, err := d.Create(ctx, auth.CreateUser{FirstName: "Budi", LastName: "Santoso", Username: "budi_s", Email: "budi@example.com", Password: "rahasia123"}); err != nil || gotPath != "/users" {
		t.Errorf("Create: %v %s", err, gotPath)
	}
	for _, want := range []string{`"email_address":["budi@example.com"]`, `"password":"rahasia123"`, `"username":"budi_s"`, `"first_name":"Budi"`, `"last_name":"Santoso"`} {
		if !strings.Contains(gotBody, want) {
			t.Errorf("body Create tidak memuat %s: %s", want, gotBody)
		}
	}
	if err := d.Delete(ctx, "user_1"); err != nil {
		t.Errorf("Delete: %v", err)
	}
	if err := d.Delete(ctx, "user_404"); !errors.Is(err, auth.ErrUserNotFound) {
		t.Errorf("Delete tidak ada: %v", err)
	}
}

func TestClerkDirectoryRejectedAndErrors(t *testing.T) {
	status := 422
	fakeClerkAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"errors":[{"code":"form_identifier_exists","message":"taken","long_message":"That email address is taken."}]}`))
	})
	d := auth.NewClerkDirectory()
	_, err := d.Create(context.Background(), auth.CreateUser{Email: "a@b.id"})
	var rej *auth.RejectedError
	if !errors.As(err, &rej) || rej.Message != "That email address is taken." {
		t.Fatalf("422: %v", err)
	}
	status = 500
	if _, err = d.Create(context.Background(), auth.CreateUser{Email: "a@b.id"}); err == nil || errors.As(err, &rej) || errors.Is(err, auth.ErrUserNotFound) {
		t.Fatalf("500 harus error umum: %v", err)
	}
}

func TestFakeDirectory(t *testing.T) {
	f := &auth.FakeDirectory{}
	ctx := context.Background()
	a, err := f.Create(ctx, auth.CreateUser{FirstName: "A", Email: "a@x.id", Username: "aa"})
	if err != nil {
		t.Fatal(err)
	}
	b := f.Add(auth.User{ID: "user_b", Email: "b@x.id", Username: "bb", Admin: true})
	if _, err := f.Create(ctx, auth.CreateUser{Email: "a@x.id", Username: "zz"}); err == nil {
		t.Error("email ganda harus ditolak")
	}
	if got, err := f.Get(ctx, b.ID); err != nil || !got.Admin {
		t.Errorf("Get: %+v %v", got, err)
	}
	list, total, err := f.List(ctx, 1, 0)
	if err != nil || total != 2 || len(list) != 1 || list[0].ID != b.ID {
		t.Errorf("List terbaru dulu: %+v %d %v", list, total, err)
	}
	if list, _, _ := f.List(ctx, 10, 5); list == nil || len(list) != 0 {
		t.Errorf("offset melewati total: %v", list)
	}
	if err := f.Delete(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.Delete(ctx, a.ID); !errors.Is(err, auth.ErrUserNotFound) {
		t.Errorf("hapus ulang: %v", err)
	}
}

func TestClerkDirectoryWithoutPrimaryEmail(t *testing.T) {
	fakeClerkAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"object":"user","id":"user_1","email_addresses":[{"id":"idn_1","email_address":"satu@example.com"}]}`))
	})
	u, err := auth.NewClerkDirectory().Get(context.Background(), "user_1")
	if err != nil || u.Email != "satu@example.com" || u.Admin {
		t.Fatalf("%+v %v", u, err)
	}
}

func TestClerkDirectoryListError(t *testing.T) {
	fakeClerkAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"errors":[{"code":"x"}]}`)) // tanpa pesan sama sekali
	})
	var rejected *auth.RejectedError
	if _, _, err := auth.NewClerkDirectory().List(context.Background(), 10, 0); !errors.As(err, &rejected) || rejected.Error() == "" {
		t.Fatalf("%v", err)
	}
}
