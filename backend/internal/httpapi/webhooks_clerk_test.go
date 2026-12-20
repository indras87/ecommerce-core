package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	svix "github.com/svix/svix-webhooks/go"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/testutil"
)

const clerkSecret = "whsec_cmVwbGFjZV9tZQ=="

const userCreated = `{"type":"user.created","data":{"first_name":"Budi","primary_email_address_id":"idn_2",` +
	`"email_addresses":[{"id":"idn_1","email_address":"lama@example.com"},{"id":"idn_2","email_address":"budi@example.com"}]}}`

// flakyMailer gagal selama fail true.
type flakyMailer struct {
	mu   sync.Mutex
	fail bool
	sent []mail.Message
}

func (m *flakyMailer) Send(_ context.Context, msg mail.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return errors.New("smtp: koneksi ditolak")
	}
	m.sent = append(m.sent, msg)
	return nil
}

func clerkRouter(t *testing.T, m mail.Mailer) (http.Handler, *svix.Webhook) {
	t.Helper()
	wh, err := svix.NewWebhook(clerkSecret)
	if err != nil {
		t.Fatal(err)
	}
	return NewRouter(Deps{Pool: testutil.NewDB(t), Verifier: auth.Fake{}, ClerkWebhook: wh, Mailer: m}), wh
}

// signedClerk mengirim payload dengan tanda tangan Svix valid untuk msgID.
func signedClerk(t *testing.T, h http.Handler, wh *svix.Webhook, msgID, payload string) *httptest.ResponseRecorder {
	t.Helper()
	ts := time.Now()
	sig, err := wh.Sign(msgID, ts, []byte(payload))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/webhooks/clerk", strings.NewReader(payload))
	req.Header.Set("svix-id", msgID)
	req.Header.Set("svix-timestamp", itoa(ts.Unix()))
	req.Header.Set("svix-signature", sig)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestClerkWebhookSignature(t *testing.T) {
	m := &mail.Fake{}
	h, wh := clerkRouter(t, m)
	rec := signedClerk(t, h, wh, "msg_1", userCreated)
	if rec.Code != 200 || len(m.Messages()) != 1 {
		t.Fatalf("valid: %d %s email=%d", rec.Code, rec.Body.String(), len(m.Messages()))
	}
	if msg := m.Messages()[0]; msg.To != "budi@example.com" || !strings.Contains(msg.HTML, "Budi") {
		t.Errorf("email utama harus dipakai: %+v", msg)
	}

	for name, mutate := range map[string]func(*http.Request){
		"tanda tangan salah": func(r *http.Request) { r.Header.Set("svix-signature", "v1,AAAA") },
		"tanpa header":       func(r *http.Request) { r.Header.Del("svix-signature") },
		"timestamp basi":     func(r *http.Request) { r.Header.Set("svix-timestamp", "1000") },
	} {
		req := httptest.NewRequest("POST", "/webhooks/clerk", strings.NewReader(userCreated))
		sig, _ := wh.Sign("msg_2", time.Now(), []byte(userCreated))
		req.Header.Set("svix-id", "msg_2")
		req.Header.Set("svix-timestamp", itoa(time.Now().Unix()))
		req.Header.Set("svix-signature", sig)
		mutate(req)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "invalid_signature") {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
	// Body diubah setelah ditandatangani.
	if rec := signedClerk(t, h, wh, "msg_3", userCreated); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	req := httptest.NewRequest("POST", "/webhooks/clerk", strings.NewReader(strings.Replace(userCreated, "Budi", "Evil", 1)))
	sig, _ := wh.Sign("msg_4", time.Now(), []byte(userCreated))
	req.Header.Set("svix-id", "msg_4")
	req.Header.Set("svix-timestamp", itoa(time.Now().Unix()))
	req.Header.Set("svix-signature", sig)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Errorf("body dimodifikasi: %d", rec.Code)
	}
	if len(m.Messages()) != 2 {
		t.Errorf("email terkirim: %d", len(m.Messages()))
	}
}

func TestClerkWebhookIdempotent(t *testing.T) {
	m := &mail.Fake{}
	h, wh := clerkRouter(t, m)
	var wg sync.WaitGroup
	codes := make([]int, 5)
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = signedClerk(t, h, wh, "msg_dup", userCreated).Code
		}()
	}
	wg.Wait()
	for _, c := range codes {
		if c != 200 {
			t.Fatalf("kode: %v", codes)
		}
	}
	if n := len(m.Messages()); n != 1 {
		t.Fatalf("email terkirim %d kali, harus 1", n)
	}
	// Tipe lain: 200 tanpa email.
	if rec := signedClerk(t, h, wh, "msg_other", `{"type":"user.updated","data":{}}`); rec.Code != 200 || len(m.Messages()) != 1 {
		t.Errorf("tipe lain: %d email=%d", rec.Code, len(m.Messages()))
	}
}

func TestClerkWebhookRetryOnMailFailure(t *testing.T) {
	m := &flakyMailer{fail: true}
	h, wh := clerkRouter(t, m)
	if rec := signedClerk(t, h, wh, "msg_retry", userCreated); rec.Code != 500 || strings.Contains(rec.Body.String(), "smtp") {
		t.Fatalf("email gagal: %d %s", rec.Code, rec.Body.String())
	}
	m.mu.Lock()
	m.fail = false
	m.mu.Unlock()
	if rec := signedClerk(t, h, wh, "msg_retry", userCreated); rec.Code != 200 {
		t.Fatalf("coba ulang: %d", rec.Code)
	}
	if len(m.sent) != 1 {
		t.Fatalf("email setelah coba ulang: %d", len(m.sent))
	}
	if rec := signedClerk(t, h, wh, "msg_retry", userCreated); rec.Code != 200 || len(m.sent) != 1 {
		t.Errorf("setelah sukses harus idempotent: %d email=%d", rec.Code, len(m.sent))
	}
}
