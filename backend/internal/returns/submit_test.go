package returns_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/refund"
	"ecommerce-core/backend/internal/returns"
	"ecommerce-core/backend/internal/testutil"
)

var (
	ctx         = context.Background()
	deliveredAt = time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
)

const photo = "https://res.cloudinary.com/demo/image/upload/v1/retur1.jpg"

func scan[T any](t *testing.T, pool *pgxpool.Pool, sql string, args ...any) (v T) {
	t.Helper()
	if err := pool.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return v
}

type env struct {
	pool *pgxpool.Pool
	svc  *returns.Service
	mail *mail.Fake
	pay  *payment.Fake
	now  time.Time
}

// newEnv memakai jam yang bisa digeser lewat e.now (satu goroutine pengatur per test).
func newEnv(t *testing.T) *env {
	t.Helper()
	pool := testutil.NewDB(t)
	e := &env{pool: pool, mail: &mail.Fake{}, pay: &payment.Fake{}, now: deliveredAt.Add(time.Hour)}
	refunds := refund.NewService(pool, e.pay, e.mail)
	e.svc = returns.NewService(pool, func() time.Time { return e.now }, e.mail, 7, "demo", refunds)
	return e
}

// newOrder membuat order delivered (delivered_at = deliveredAt) dengan dua varian: item A qty 3 (100000) dan item B qty 1 (100000).
func (e *env) newOrder(t *testing.T, userID string) (orderID, itemA, itemB, varA, varB int64) {
	t.Helper()
	varA = testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	varB = testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 10})
	orderID = testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{UserID: userID, Status: "delivered", Items: []testutil.ItemOpts{{VariantID: varA, Quantity: 3}, {VariantID: varB, Quantity: 1}}})
	if _, err := e.pool.Exec(ctx, `UPDATE orders SET delivered_at=$2 WHERE id=$1`, orderID, deliveredAt); err != nil {
		t.Fatal(err)
	}
	itemA = scan[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1 AND variant_id=$2`, orderID, varA)
	itemB = scan[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1 AND variant_id=$2`, orderID, varB)
	return
}

func submitIn(item int64, qty int) returns.SubmitInput {
	return returns.SubmitInput{
		Items: []returns.SubmitItem{{OrderItemID: item, Quantity: qty}}, Reason: "damaged",
		Description: "Jahitan lengan robek saat dibuka.", PhotoURLs: []string{photo},
	}
}

func TestSubmitSuccess(t *testing.T) {
	e := newEnv(t)
	order1, itemA, _, _, _ := e.newOrder(t, "u1")
	id, err := e.svc.Submit(ctx, "u1", order1, submitIn(itemA, 2))
	if err != nil || id == 0 {
		t.Fatalf("%d %v", id, err)
	}
	if scan[string](t, e.pool, `SELECT status FROM return_requests WHERE id=$1`, id) != "requested" ||
		scan[int](t, e.pool, `SELECT quantity FROM return_request_items WHERE return_request_id=$1`, id) != 2 ||
		scan[string](t, e.pool, `SELECT photo_urls[1] FROM return_requests WHERE id=$1`, id) != photo ||
		scan[string](t, e.pool, `SELECT user_id FROM return_requests WHERE id=$1`, id) != "u1" {
		t.Error("data retur")
	}
	if scan[int](t, e.pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='return_requested'`, order1) != 1 {
		t.Error("event return_requested")
	}
	if m := e.mail.Messages(); len(m) != 1 || m[0].To != "u@x.id" || !strings.Contains(m[0].Subject, "Pengajuan retur") {
		t.Errorf("email: %+v", m)
	}
	// tanpa foto: photo_urls kosong, bukan NULL
	o2, a2, _, _, _ := e.newOrder(t, "u1")
	in := submitIn(a2, 1)
	in.PhotoURLs = nil
	id2, err := e.svc.Submit(ctx, "u1", o2, in)
	if err != nil || scan[int](t, e.pool, `SELECT cardinality(photo_urls) FROM return_requests WHERE id=$1`, id2) != 0 {
		t.Fatalf("tanpa foto: %v", err)
	}
}

func TestSubmitOwnership404(t *testing.T) {
	e := newEnv(t)
	orderID, itemA, _, _, _ := e.newOrder(t, "u1")
	if _, err := e.svc.Submit(ctx, "u2", orderID, submitIn(itemA, 1)); !errors.Is(err, returns.ErrNotFound) {
		t.Fatalf("milik orang lain: %v", err)
	}
	if _, err := e.svc.Submit(ctx, "u1", 999999, submitIn(itemA, 1)); !errors.Is(err, returns.ErrNotFound) {
		t.Fatalf("tidak ada: %v", err)
	}
	if scan[int](t, e.pool, `SELECT count(*) FROM return_requests`) != 0 {
		t.Fatal("tidak boleh ada retur")
	}
}

func TestSubmitOrderMustBeDelivered(t *testing.T) {
	e := newEnv(t)
	for _, st := range []string{"pending_payment", "paid", "shipped", "cancelled", "refunded"} {
		v := testutil.MakeVariant(t, e.pool, testutil.VariantOpts{Stock: 5})
		id := testutil.MakeOrderWithItems(t, e.pool, testutil.OrderOpts{Status: st, Items: []testutil.ItemOpts{{VariantID: v, Quantity: 1}}})
		item := scan[int64](t, e.pool, `SELECT id FROM order_items WHERE order_id=$1`, id)
		if _, err := e.svc.Submit(ctx, "u1", id, submitIn(item, 1)); !errors.Is(err, returns.ErrOrderNotReturnable) {
			t.Errorf("%s: %v", st, err)
		}
	}
}

func TestSubmitWindowBoundary(t *testing.T) {
	e := newEnv(t)
	o1, a1, _, _, _ := e.newOrder(t, "u1")
	o2, a2, _, _, _ := e.newOrder(t, "u1")
	deadline := deliveredAt.Add(7 * 24 * time.Hour)
	e.now = deadline // tepat di batas: diterima
	if _, err := e.svc.Submit(ctx, "u1", o1, submitIn(a1, 1)); err != nil {
		t.Fatalf("tepat di batas: %v", err)
	}
	e.now = deadline.Add(time.Second)
	if _, err := e.svc.Submit(ctx, "u1", o2, submitIn(a2, 1)); !errors.Is(err, returns.ErrWindowClosed) {
		t.Fatalf("lewat 1 detik: %v", err)
	}
}

func TestSubmitOneActivePerOrder(t *testing.T) {
	e := newEnv(t)
	orderID, itemA, _, _, _ := e.newOrder(t, "u1")
	first, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 1)); !errors.Is(err, returns.ErrAlreadyActive) {
		t.Fatalf("kedua saat aktif: %v", err)
	}
	for _, st := range []string{"rejected", "cancelled"} {
		e.setStatus(t, first, st)
		var err error
		if first, err = e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 1)); err != nil {
			t.Fatalf("setelah %s: %v", st, err)
		}
	}
}

func (e *env) setStatus(t *testing.T, returnID int64, status string) {
	t.Helper()
	if _, err := e.pool.Exec(ctx, `UPDATE return_requests SET status=$2 WHERE id=$1`, returnID, status); err != nil {
		t.Fatal(err)
	}
}

func TestSubmitQuantityAccumulates(t *testing.T) {
	e := newEnv(t)
	orderID, itemA, itemB, _, _ := e.newOrder(t, "u1") // item A dibeli 3
	if _, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 4)); !errors.Is(err, returns.ErrQuantityExceeds) {
		t.Fatalf("lebih dari dibeli: %v", err)
	}
	first, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 2))
	if err != nil {
		t.Fatal(err)
	}
	e.setStatus(t, first, "refunded") // sudah selesai: tidak aktif tetapi jumlahnya tetap terpakai
	if _, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 2)); !errors.Is(err, returns.ErrQuantityExceeds) {
		t.Fatalf("akumulasi 2+2 > 3: %v", err)
	}
	second, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 1))
	if err != nil {
		t.Fatalf("sisa 1: %v", err)
	}
	e.setStatus(t, second, "rejected") // ditolak: jumlahnya dilepas
	if _, err := e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 1)); err != nil {
		t.Fatalf("setelah rejected: %v", err)
	}
	if _, err := e.svc.Submit(ctx, "u9", orderID, submitIn(itemB, 1)); !errors.Is(err, returns.ErrNotFound) {
		t.Fatal("pemilik salah")
	}
}

func TestSubmitValidation(t *testing.T) {
	e := newEnv(t)
	orderID, itemA, itemB, _, _ := e.newOrder(t, "u1")
	other, otherItem, _, _, _ := e.newOrder(t, "u1")
	_ = other
	mut := func(f func(*returns.SubmitInput)) returns.SubmitInput {
		in := submitIn(itemA, 1)
		f(&in)
		return in
	}
	badInput := map[string]returns.SubmitInput{
		"tanpa item":      mut(func(in *returns.SubmitInput) { in.Items = nil }),
		"item ganda":      mut(func(in *returns.SubmitInput) { in.Items = append(in.Items, in.Items[0]) }),
		"quantity nol":    mut(func(in *returns.SubmitInput) { in.Items[0].Quantity = 0 }),
		"id nol":          mut(func(in *returns.SubmitInput) { in.Items[0].OrderItemID = 0 }),
		"item order lain": mut(func(in *returns.SubmitInput) { in.Items[0].OrderItemID = otherItem }),
		"alasan asing":    mut(func(in *returns.SubmitInput) { in.Reason = "bosan" }),
		"deskripsi 9":     mut(func(in *returns.SubmitInput) { in.Description = "123456789" }),
		"deskripsi spasi": mut(func(in *returns.SubmitInput) { in.Description = "          x          " }),
		"deskripsi 1001":  mut(func(in *returns.SubmitInput) { in.Description = strings.Repeat("a", 1001) }),
		"deskripsi NUL":   mut(func(in *returns.SubmitInput) { in.Description = "Jahitan robek\x00 saat dibuka" }),
		"empat foto":      mut(func(in *returns.SubmitInput) { in.PhotoURLs = []string{photo, photo, photo, photo} }),
	}
	for name, in := range badInput {
		var ie *order.InputError
		if _, err := e.svc.Submit(ctx, "u1", orderID, in); !errors.As(err, &ie) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, u := range map[string]string{
		"domain lain":     "https://evil.example/demo/image.jpg",
		"cloud lain":      "https://res.cloudinary.com/lain/image/upload/a.jpg",
		"http":            "http://res.cloudinary.com/demo/a.jpg",
		"host menyamar":   "https://res.cloudinary.com.evil.example/demo/a.jpg",
		"userinfo":        "https://x@res.cloudinary.com/demo/a.jpg",
		"spasi":           "https://res.cloudinary.com/demo/a b.jpg",
		"kontrol":         "https://res.cloudinary.com/demo/a\x00.jpg",
		"terlalu panjang": "https://res.cloudinary.com/demo/" + strings.Repeat("a", 500),
		"kosong":          "",
	} {
		in := submitIn(itemA, 1)
		in.PhotoURLs = []string{u}
		if _, err := e.svc.Submit(ctx, "u1", orderID, in); !errors.Is(err, returns.ErrInvalidPhotoURL) {
			t.Errorf("foto %s: %v", name, err)
		}
	}
	_ = itemB
	if scan[int](t, e.pool, `SELECT count(*) FROM return_requests`) != 0 {
		t.Fatal("input ditolak tidak boleh menyimpan retur")
	}
}

func TestSubmitConcurrentOnlyOneWins(t *testing.T) {
	e := newEnv(t)
	orderID, itemA, _, _, _ := e.newOrder(t, "u1")
	const workers = 8
	errs := make([]error, workers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = e.svc.Submit(ctx, "u1", orderID, submitIn(itemA, 1))
		}()
	}
	close(start)
	wg.Wait()
	ok := 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, returns.ErrAlreadyActive):
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if ok != 1 || scan[int](t, e.pool, `SELECT count(*) FROM return_requests`) != 1 || len(e.mail.Messages()) != 1 {
		t.Fatalf("ok=%d", ok)
	}
}

func TestCanTransition(t *testing.T) {
	all := []string{"requested", "approved", "shipped_back", "received", "refunded", "rejected", "cancelled"}
	allowed := map[[3]string]bool{
		{"requested", "cancelled", "customer"}: true, {"requested", "approved", "admin"}: true,
		{"requested", "rejected", "admin"}: true, {"approved", "shipped_back", "customer"}: true,
		{"shipped_back", "received", "admin"}: true, {"received", "refunded", "admin"}: true,
	}
	for _, from := range all {
		for _, to := range all {
			for _, actor := range []returns.Actor{returns.Customer, returns.Admin} {
				want := allowed[[3]string{from, to, string(actor)}]
				if got := returns.CanTransition(from, to, actor); got != want {
					t.Errorf("%s → %s oleh %s: got %v want %v", from, to, actor, got, want)
				}
			}
		}
	}
}
