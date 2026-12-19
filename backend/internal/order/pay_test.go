package order_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/testutil"
)

// Konteks request dibatalkan di dalam CreatePayment (client putus). Baik saat provider gagal maupun saat
// penyimpanan data pembayaran gagal, order harus dibatalkan dan stok serta voucher kembali.
// Uji mutasi: ganti context.WithoutCancel(ctx) dengan ctx di kompensasi provider gagal atau di
// kompensasi simpan gagal (pay.go), test yang bersangkutan harus gagal.
func TestStartPaymentCompensatesWhenRequestContextCancelled(t *testing.T) {
	cases := []struct {
		name   string
		result payment.Payment
		err    error
		reason string
	}{
		{"provider gagal", payment.Payment{}, errors.New("provider mati"), "payment_provider_error"},
		// NUL ditolak PostgreSQL (22021) sehingga SetPaymentProviderInfo gagal setelah provider sukses.
		{"simpan data gagal", payment.Payment{ProviderRef: "REF\x00X", RedirectURL: "https://pay.example/x"}, nil, "payment_info_save_failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := testutil.NewDB(t)
			v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
			testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "SEKALI", UsageLimit: 1})
			svc := checkoutSvc(pool, time.Now())
			res, err := svc.Checkout(ctx, input("u1", "SEKALI", order.Item{VariantID: v, Quantity: 2}))
			if err != nil {
				t.Fatal(err)
			}

			reqCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			prov := &payment.Fake{CreateFn: func(context.Context, payment.CreateRequest) (payment.Payment, error) {
				cancel()
				return tc.result, tc.err
			}}
			_, err = svc.StartPayment(reqCtx, res, payment.Customer{Email: "u1@x.id"}, res.Items, "https://store.example/r", prov)
			if !errors.Is(err, order.ErrPaymentProvider) {
				t.Fatalf("want ErrPaymentProvider, got %v", err)
			}

			if got := scan[string](t, pool, `SELECT status FROM orders WHERE id=$1`, res.OrderID); got != "cancelled" {
				t.Errorf("status order %q", got)
			}
			if got := scan[string](t, pool, `SELECT status FROM payments WHERE order_id=$1`, res.OrderID); got != "failed" {
				t.Errorf("status payment %q", got)
			}
			if stockOf(t, pool, v) != 5 {
				t.Errorf("stok %d, want 5", stockOf(t, pool, v))
			}
			if n := count(t, pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NULL`); n != 0 {
				t.Errorf("redemption aktif: %d", n)
			}
			if n := count(t, pool, `SELECT count(*) FROM inventory_movements WHERE order_id=$1 AND reason='order_released'`, res.OrderID); n != 1 {
				t.Errorf("movement order_released: %d", n)
			}
			if r := scan[string](t, pool, `SELECT data->>'reason' FROM order_events WHERE order_id=$1 AND event_type='order_cancelled'`, res.OrderID); r != tc.reason {
				t.Errorf("alasan pembatalan %q, want %q", r, tc.reason)
			}
		})
	}
}
