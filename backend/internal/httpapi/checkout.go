package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
)

type checkoutHandler struct {
	orders   *order.Service
	provider payment.Provider
	storeURL string
}

// checkoutError memetakan error layanan checkout ke respons API; error lain menjadi 500.
func checkoutError(err error) error {
	var changed *order.PriceChangedError
	if errors.As(err, &changed) {
		return &APIError{http.StatusConflict, "price_changed", "Harga berubah. Periksa total baru, lalu tekan Bayar lagi.", map[string]int64{"total": changed.Total}}
	}
	var oos *order.OutOfStockError
	var ie *order.InputError
	switch {
	case errors.As(err, &oos):
		items := make([]map[string]any, 0, len(oos.Items))
		for _, it := range oos.Items {
			items = append(items, map[string]any{"variantId": it.VariantID, "requested": it.Requested, "available": it.Available})
		}
		return &APIError{http.StatusConflict, "out_of_stock", "Stok tidak mencukupi", map[string]any{"items": items}}
	case errors.As(err, &ie):
		return ErrBadRequest(ie.Code, ie.Message)
	case errors.Is(err, order.ErrShippingProvider):
		slog.Error("provider shipping gagal saat checkout", "error", err)
		return &APIError{http.StatusBadGateway, "shipping_provider_error", "Gagal mengambil tarif pengiriman", nil}
	}
	return voucherError(err)
}

// checkout membuat order lalu pembayaran. Harga, ongkir, diskon dan total dihitung server; client
// hanya mengirim varian, jumlah, alamat, pilihan kurir/layanan dan kode voucher.
func (h *checkoutHandler) checkout(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Items    []cartLineIn `json:"items"`
		Address  addressIn    `json:"address"`
		Shipping struct {
			Courier string `json:"courier"`
			Service string `json:"service"`
		} `json:"shipping"`
		VoucherCode   string `json:"voucherCode"`
		ExpectedTotal *int64 `json:"expectedTotal"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	principal, _ := auth.FromContext(r.Context())
	items := make([]order.Item, len(body.Items))
	for i, it := range body.Items {
		items[i] = order.Item{VariantID: it.VariantID, Quantity: it.Quantity}
	}
	addr := body.Address.toShipping()
	res, err := h.orders.Checkout(r.Context(), order.CheckoutInput{
		UserID: principal.UserID, Email: principal.Email, Name: principal.Name, Items: items, Address: addr,
		Courier: body.Shipping.Courier, Service: body.Shipping.Service, VoucherCode: body.VoucherCode,
		PaymentProvider: h.provider.Name(), ExpectedTotal: body.ExpectedTotal,
	})
	if err != nil {
		WriteError(w, checkoutError(err))
		return
	}

	name := principal.Name
	if name == "" {
		name = addr.RecipientName
	}
	returnURL := h.storeURL + "/orders/" + strconv.FormatInt(res.OrderID, 10) + "/result"
	pay, err := h.orders.StartPayment(r.Context(), res, payment.Customer{Name: name, Email: principal.Email, Phone: addr.Phone}, res.Items, returnURL, h.provider)
	if errors.Is(err, order.ErrPaymentProvider) {
		slog.Error("provider pembayaran gagal saat checkout", "orderId", res.OrderID, "error", err)
		WriteError(w, &APIError{http.StatusBadGateway, "payment_provider_error", "Gagal membuat pembayaran, silakan coba lagi", nil})
		return
	}
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, map[string]any{
		"orderId": res.OrderID, "total": res.Total,
		"payment": map[string]any{"reference": res.Reference, "redirectUrl": pay.RedirectURL, "expiresAt": res.ExpiresAt.UTC()},
	})
}
