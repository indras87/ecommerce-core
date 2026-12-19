package order

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/payment"
)

// ErrPaymentProvider membungkus kegagalan provider pembayaran saat membuat pembayaran.
var ErrPaymentProvider = errors.New("order: provider pembayaran gagal")

// StartPayment meminta provider membuat pembayaran untuk order yang baru di-commit (di luar transaksi).
// Sukses: URL redirect dan referensi provider disimpan. Gagal: order dibatalkan lewat CancelUnpaid
// (stok dan voucher kembali tepat sekali) dan error yang membungkus ErrPaymentProvider dikembalikan.
// Jika proses mati sebelum kompensasi selesai, job kedaluwarsa membatalkan order setelah expires_at.
func (s *Service) StartPayment(ctx context.Context, res CheckoutResult, customer payment.Customer, items []payment.Item, returnURL string, prov payment.Provider) (payment.Payment, error) {
	pay, err := prov.CreatePayment(ctx, payment.CreateRequest{
		Reference: res.Reference, Amount: res.Total, ExpiresAt: res.ExpiresAt,
		ReturnURL: returnURL, Customer: customer, Items: items,
	})
	if err != nil {
		// Konteks request bisa sudah dibatalkan (client putus); kompensasi tetap harus jalan.
		if _, cerr := s.CancelUnpaid(context.WithoutCancel(ctx), res.OrderID, "failed", "payment_provider_error"); cerr != nil {
			slog.Error("kompensasi pembayaran gagal; job kedaluwarsa akan membatalkan", "orderId", res.OrderID, "error", cerr)
		}
		return payment.Payment{}, fmt.Errorf("%w: %v", ErrPaymentProvider, err)
	}
	err = gen.New(s.Pool).SetPaymentProviderInfo(ctx, gen.SetPaymentProviderInfoParams{
		ID:                res.PaymentID,
		RedirectUrl:       pgtype.Text{String: pay.RedirectURL, Valid: pay.RedirectURL != ""},
		ProviderReference: pgtype.Text{String: pay.ProviderRef, Valid: pay.ProviderRef != ""},
	})
	if err != nil {
		return payment.Payment{}, fmt.Errorf("simpan data pembayaran: %w", err)
	}
	return pay, nil
}
