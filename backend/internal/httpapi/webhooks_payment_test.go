package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/testutil"
)

type webhookEnv struct {
	h    http.Handler
	pool *pgxpool.Pool
	pay  *payment.Fake
	mail *mail.Fake
}

func newWebhookEnv(t *testing.T) webhookEnv {
	t.Helper()
	pool := testutil.NewDB(t)
	orders := order.NewService(pool, nil, 30*time.Minute)
	m := &mail.Fake{}
	orders.Mailer = m
	pay := &payment.Fake{}
	h := NewRouter(Deps{Pool: pool, Verifier: testVerifier, Orders: orders, Payment: pay, StoreURL: storeURL})
	return webhookEnv{h, pool, pay, m}
}

// newOrder membuat order pending dengan dua unit varian bertok 10 dan payment milik provider Fake.
func (e webhookEnv) newOrder(t *testing.T, voucherCode string) (orderID, variantID int64, ref string, amount int64) {
	t.Helper()
	variantID = testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	if voucherCode != "" {
		testutil.MakeVoucher(t, e.pool, testutil.VoucherOpts{Code: voucherCode, UsageLimit: 1})
	}
	orderID = testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{
		Items: []testutil.ItemOpts{{VariantID: variantID, Quantity: 2}}, VoucherCode: voucherCode,
	})
	if _, err := e.pool.Exec(context.Background(), `UPDATE payments SET provider=$1 WHERE order_id=$2`, e.pay.Name(), orderID); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(context.Background(), `SELECT reference, amount FROM payments WHERE order_id=$1`, orderID).Scan(&ref, &amount); err != nil {
		t.Fatal(err)
	}
	return
}

// send mengantrekan satu notifikasi lalu memanggil webhook. Antrean Fake aman konkuren.
func (e webhookEnv) send(ref string, amount int64, status string) *httptest.ResponseRecorder {
	e.pay.Enqueue(payment.Notification{Kind: payment.KindPayment, Reference: ref, Status: status, Amount: amount, Raw: []byte(`{"status":"` + status + `"}`)})
	return e.post()
}

func (e webhookEnv) post() *httptest.ResponseRecorder {
	return do(e.h, "POST", "/webhooks/payments/"+e.pay.Name(), "", `{}`)
}

func (e webhookEnv) status(t *testing.T, orderID int64) string {
	return one[string](t, e.pool, `SELECT status FROM orders WHERE id=$1`, orderID)
}

func TestWebhookInvalidSignature(t *testing.T) {
	e := newWebhookEnv(t)
	orderID, _, _, _ := e.newOrder(t, "")
	if rec := e.post(); rec.Code != 401 { // antrean kosong = tanda tangan tidak valid
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	if e.status(t, orderID) != "pending_payment" || len(e.mail.Messages()) != 0 {
		t.Error("order tidak boleh berubah")
	}
}

func TestWebhookPaid(t *testing.T) {
	e := newWebhookEnv(t)
	orderID, v, ref, amount := e.newOrder(t, "")
	if rec := e.send(ref, amount, "paid"); rec.Code != 200 || rec.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	if e.status(t, orderID) != "paid" || one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 8 {
		t.Error("order harus paid dan stok tetap terpotong")
	}
	msgs := e.mail.Messages()
	if len(msgs) != 1 || msgs[0].To != "u@x.id" {
		t.Fatalf("email: %+v", msgs)
	}
}

func TestWebhookDuplicatePaid(t *testing.T) {
	e := newWebhookEnv(t)
	orderID, _, ref, amount := e.newOrder(t, "")
	for i := 0; i < 3; i++ {
		if rec := e.send(ref, amount, "paid"); rec.Code != 200 {
			t.Fatalf("kiriman %d: %d %q", i, rec.Code, rec.Body.String())
		}
	}
	if e.status(t, orderID) != "paid" || len(e.mail.Messages()) != 1 ||
		one[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='payment_paid'`, orderID) != 1 {
		t.Errorf("harus paid, satu email, satu event: email %d", len(e.mail.Messages()))
	}
}

func TestWebhookRegressIgnored(t *testing.T) {
	e := newWebhookEnv(t)
	orderID, v, ref, amount := e.newOrder(t, "")
	e.send(ref, amount, "paid")
	for _, st := range []string{"pending", "failed", "expired"} {
		if rec := e.send(ref, amount, st); rec.Code != 200 {
			t.Fatalf("%s: %d", st, rec.Code)
		}
	}
	if e.status(t, orderID) != "paid" || one[string](t, e.pool, `SELECT status FROM payments WHERE order_id=$1`, orderID) != "paid" ||
		one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 8 {
		t.Error("status mundur tidak boleh mengubah order, payment atau stok")
	}
}

func TestWebhookFailedAndExpiredCancel(t *testing.T) {
	for _, st := range []string{"failed", "expired"} {
		t.Run(st, func(t *testing.T) {
			e := newWebhookEnv(t)
			orderID, v, ref, amount := e.newOrder(t, "KUPON1")
			if rec := e.send(ref, amount, st); rec.Code != 200 {
				t.Fatalf("got %d %q", rec.Code, rec.Body.String())
			}
			if e.status(t, orderID) != "cancelled" || one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 10 {
				t.Error("order harus cancelled dan stok kembali")
			}
			if one[int](t, e.pool, `SELECT count(*) FROM voucher_redemptions WHERE order_id=$1 AND released_at IS NOT NULL`, orderID) != 1 {
				t.Error("voucher harus dilepas")
			}
			e.send(ref, amount, st) // ulang: stok tidak bertambah lagi
			if one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 10 || len(e.mail.Messages()) != 0 {
				t.Error("pengulangan tidak boleh mengembalikan stok atau mengirim email")
			}
		})
	}
}

func TestWebhookAmountMismatch400(t *testing.T) {
	e := newWebhookEnv(t)
	orderID, v, ref, amount := e.newOrder(t, "")
	for _, st := range []string{"paid", "failed"} {
		rec := e.send(ref, amount-1, st)
		if rec.Code != 400 || errCode(t, rec) != "amount_mismatch" {
			t.Fatalf("%s: %d %q", st, rec.Code, rec.Body.String())
		}
	}
	if e.status(t, orderID) != "pending_payment" || one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v) != 8 || len(e.mail.Messages()) != 0 {
		t.Error("order tidak boleh berubah")
	}
}

func TestWebhookUnknownReference404(t *testing.T) {
	e := newWebhookEnv(t)
	e.newOrder(t, "")
	if rec := e.send("PAY-TIDAK-ADA", 1000, "paid"); rec.Code != 404 {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

// Notifikasi refund ditangani modul refund (lihat TestRefundWebhookFinalize); di sini hanya dipastikan
// refund yang tidak dikenal dibalas 404 dan tidak pernah diperlakukan sebagai notifikasi pembayaran.
func TestWebhookRefundKindNotTreatedAsPayment(t *testing.T) {
	e := newWebhookEnv(t)
	orderID, _, ref, amount := e.newOrder(t, "")
	e.pay.Enqueue(payment.Notification{Kind: payment.KindRefund, Reference: ref, Status: "succeeded", Amount: amount, RefundRef: "R1"})
	if rec := e.post(); rec.Code != 404 {
		t.Fatalf("got %d", rec.Code)
	}
	if e.status(t, orderID) != "pending_payment" {
		t.Error("notifikasi refund tidak boleh mengubah order")
	}
}

// Campuran paid/failed/expired lewat HTTP untuk satu order: hasil akhir konsisten, stok kembali paling banyak sekali.
// Uji mutasi: hapus "FOR UPDATE" dari GetOrderForUpdate dan GetPaymentForUpdate (orders.sql, make sqlc);
// test ini harus gagal. Sudah dicoba.
func TestWebhookPaidAndFailedRace(t *testing.T) {
	e := newWebhookEnv(t)
	const rounds, workers = 15, 10
	for r := 0; r < rounds; r++ {
		orderID, v, ref, amount := e.newOrder(t, fmt.Sprintf("RACE%d", r))
		before := len(e.mail.Messages())
		// Notifikasi diantrekan dulu agar setiap permintaan mendapat satu notifikasi; urutan pengambilan acak.
		for i := range workers {
			e.pay.Enqueue(payment.Notification{Kind: payment.KindPayment, Reference: ref, Amount: amount,
				Status: [...]string{"paid", "failed", "paid", "expired"}[i%4], Raw: []byte(`{}`)})
		}
		start := make(chan struct{})
		var wg sync.WaitGroup
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if rec := e.post(); rec.Code != 200 {
					t.Errorf("got %d %q", rec.Code, rec.Body.String())
				}
			}()
		}
		close(start)
		wg.Wait()

		stock := one[int](t, e.pool, `SELECT stock FROM product_variants WHERE id=$1`, v)
		emails := len(e.mail.Messages()) - before
		released := one[int](t, e.pool, `SELECT count(*) FROM voucher_redemptions WHERE order_id=$1 AND released_at IS NOT NULL`, orderID)
		switch s := e.status(t, orderID); s {
		case "paid":
			if stock != 8 || emails != 1 || released != 0 {
				t.Fatalf("putaran %d paid: stok %d email %d dilepas %d", r, stock, emails, released)
			}
		case "cancelled":
			if stock != 10 || emails != 0 || released != 1 ||
				one[int](t, e.pool, `SELECT count(*) FROM inventory_movements WHERE order_id=$1 AND reason='order_released'`, orderID) != 1 {
				t.Fatalf("putaran %d cancelled: stok %d email %d dilepas %d", r, stock, emails, released)
			}
		default:
			t.Fatalf("putaran %d status %q", r, s)
		}
	}
}

// checkingFake adalah Fake yang bisa ditanya status, seperti Midtrans.
type checkingFake struct {
	*payment.Fake
	status string
	amount int64
	err    error
	calls  int
}

func (c *checkingFake) CheckStatus(_ context.Context, ref string) (payment.Notification, error) {
	c.calls++
	return payment.Notification{Kind: payment.KindPayment, Reference: ref, Status: c.status, Amount: c.amount}, c.err
}

// Webhook tidak sampai: status pembayaran tetap diperbarui saat pelanggan membuka halaman hasil.
func TestPaymentStatusDitanyakanKeProvider(t *testing.T) {
	e := newWebhookEnv(t)
	id, _, _, amount := e.newOrder(t, "")
	if _, err := e.pool.Exec(context.Background(), `UPDATE orders SET user_id='u1' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	prov := &checkingFake{Fake: e.pay, status: payment.StatusPending}
	orders := order.NewService(e.pool, nil, 30*time.Minute)
	orders.Mailer = e.mail
	h := NewRouter(Deps{Pool: e.pool, Verifier: auth.Fake{"user": {UserID: "u1", Email: "u@x.id"}}, Orders: orders, Payment: prov, StoreURL: storeURL})
	get := func() any {
		rec := do(h, "GET", "/api/orders/"+itoa(id)+"/payment", "user", "")
		if rec.Code != 200 {
			t.Fatalf("%d %q", rec.Code, rec.Body.String())
		}
		return decodeMap(t, rec)["status"]
	}
	if got := get(); got != "pending" {
		t.Fatalf("belum dibayar: %v", got)
	}
	prov.err = errors.New("jaringan")
	if got := get(); got != "pending" {
		t.Fatalf("provider gagal tidak boleh mengubah status: %v", got)
	}
	prov.err, prov.status, prov.amount = nil, payment.StatusPaid, amount-1
	if got := get(); got != "pending" || e.status(t, id) != "pending_payment" {
		t.Fatalf("jumlah berbeda harus ditolak: %v", got)
	}
	prov.amount = amount
	if got := get(); got != "paid" || e.status(t, id) != "paid" {
		t.Fatalf("sudah dibayar: %v", got)
	}
	calls := prov.calls
	if get(); prov.calls != calls {
		t.Error("pembayaran yang sudah final tidak perlu ditanyakan lagi")
	}
}
