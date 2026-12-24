package order

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/inventory"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/voucher"
)

const (
	maxCheckoutItems = 50
	maxItemQuantity  = 20
)

// ErrShippingProvider membungkus kegagalan provider pengiriman saat menghitung ongkir.
var ErrShippingProvider = errors.New("order: provider pengiriman gagal")

// InputError adalah input checkout yang ditolak (HTTP 400). Code stabil untuk client.
type InputError struct{ Code, Message string }

func (e *InputError) Error() string { return e.Code + ": " + e.Message }

func invalid(field, msg string) *InputError {
	return &InputError{Code: "validation_error", Message: field + ": " + msg}
}

// OutOfStockItem menyebut varian yang stoknya kurang beserta jumlah yang diminta dan yang tersedia.
type OutOfStockItem struct {
	VariantID            int64
	Requested, Available int32
}

// OutOfStockError memuat SEMUA varian yang kurang, bukan hanya yang pertama.
type OutOfStockError struct{ Items []OutOfStockItem }

func (e *OutOfStockError) Error() string { return "stok tidak mencukupi" }

// PriceChangedError: total server berbeda dari yang dilihat pembeli, jadi order tidak dibuat.
type PriceChangedError struct{ Total int64 }

func (e *PriceChangedError) Error() string { return "harga berubah" }

type Item struct {
	VariantID int64
	Quantity  int
}

type CheckoutInput struct {
	UserID, Email, Name string
	Items               []Item
	Address             shipping.Address
	Courier, Service    string
	VoucherCode         string
	PaymentProvider     string // nama provider pembayaran; disimpan di payments.provider
	// ExpectedTotal adalah total yang dilihat pembeli; nil berarti tidak diperiksa.
	ExpectedTotal *int64
}

type CheckoutResult struct {
	OrderID, PaymentID int64
	Reference          string
	Total              int64
	ExpiresAt          time.Time
	Items              []payment.Item // baris barang untuk provider pembayaran
}

func (in CheckoutInput) validate() error {
	if strings.TrimSpace(in.Email) == "" {
		return &InputError{Code: "email_required", Message: "Email akun wajib ada untuk checkout"}
	}
	if n := len(in.Items); n < 1 || n > maxCheckoutItems {
		return invalid("items", "harus 1 sampai 50 item")
	}
	seen := make(map[int64]bool, len(in.Items))
	for _, it := range in.Items {
		if it.VariantID < 1 {
			return invalid("variantId", "tidak valid")
		}
		if it.Quantity < 1 || it.Quantity > maxItemQuantity {
			return invalid("quantity", "harus 1 sampai 20")
		}
		if seen[it.VariantID] {
			return &InputError{Code: "duplicate_variant", Message: "Varian yang sama tidak boleh muncul dua kali"}
		}
		seen[it.VariantID] = true
	}
	if in.Courier == "" || in.Service == "" {
		return invalid("shipping", "courier dan service wajib diisi")
	}
	for _, f := range []struct{ name, v string }{{"courier", in.Courier}, {"service", in.Service}, {"voucherCode", in.VoucherCode}} {
		if shipping.HasControl(f.v) {
			return invalid(f.name, "tidak boleh berisi karakter kontrol")
		}
	}
	if in.PaymentProvider == "" {
		return errors.New("order: PaymentProvider belum diisi")
	}
	if err := in.Address.Validate(); err != nil {
		var ve *shipping.ValidationError
		if errors.As(err, &ve) {
			return invalid(ve.Field, ve.Message)
		}
		return err
	}
	return nil
}

func newReference() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "PAY-" + hex.EncodeToString(b), nil
}

func imageFor(images []byte, color string) string {
	var m map[string]string
	if json.Unmarshal(images, &m) != nil {
		return ""
	}
	return m[color]
}

// shippingPrice menghitung ongkir dari provider (bukan dari client) untuk tarif courier+service yang dipilih.
func (s *Service) shippingPrice(ctx context.Context, in CheckoutInput, ids []int64) (int64, error) {
	rows, err := gen.New(s.Pool).GetVariantsByIDs(ctx, gen.GetVariantsByIDsParams{At: pgtype.Timestamptz{Time: s.Clock(), Valid: true}, Ids: ids})
	if err != nil {
		return 0, err
	}
	if len(rows) != len(ids) {
		return 0, &InputError{Code: "variant_not_found", Message: "Varian tidak ditemukan"}
	}
	qty := make(map[int64]int, len(in.Items))
	for _, it := range in.Items {
		qty[it.VariantID] = it.Quantity
	}
	var weight int
	items := make([]shipping.Item, 0, len(rows))
	for _, r := range rows {
		q := qty[r.ID]
		weight += int(r.WeightGrams) * q
		items = append(items, shipping.Item{Name: r.ProductName, Value: r.Price, WeightGrams: int(r.WeightGrams), Quantity: q})
	}
	rates, err := s.Shipping.Rates(ctx, shipping.RateRequest{Origin: s.Origin, Destination: in.Address, WeightGrams: weight, Items: items})
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrShippingProvider, err)
	}
	for _, rt := range rates {
		if rt.Courier == in.Courier && rt.Service == in.Service {
			return rt.Price, nil
		}
	}
	return 0, &InputError{Code: "shipping_rate_not_found", Message: "Tarif pengiriman tidak ditemukan"}
}

// Checkout membuat order pending_payment dalam satu transaksi: kunci varian (id naik), cek stok, hitung
// harga dari harga terkunci, klaim voucher (dikunci SETELAH varian), simpan order, item, redemption,
// payment pending, potong stok, dan catat event. Provider pembayaran TIDAK dipanggil di sini (lihat StartPayment).
func (s *Service) Checkout(ctx context.Context, in CheckoutInput) (CheckoutResult, error) {
	if err := in.validate(); err != nil {
		return CheckoutResult{}, err
	}
	ids := make([]int64, len(in.Items))
	qty := make(map[int64]int32, len(in.Items))
	for i, it := range in.Items {
		ids[i] = it.VariantID
		qty[it.VariantID] = int32(it.Quantity)
	}
	slices.Sort(ids)

	shipCost, err := s.shippingPrice(ctx, in, ids)
	if err != nil {
		return CheckoutResult{}, err
	}
	reference, err := newReference()
	if err != nil {
		return CheckoutResult{}, err
	}

	var res CheckoutResult
	err = db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		now := s.Clock()

		locked, err := q.LockVariantsForCheckout(ctx, gen.LockVariantsForCheckoutParams{At: pgtype.Timestamptz{Time: now, Valid: true}, Ids: ids}) // ORDER BY id + FOR UPDATE
		if err != nil {
			return err
		}
		if len(locked) != len(ids) {
			return &InputError{Code: "variant_not_found", Message: "Varian tidak ditemukan"}
		}
		var short []OutOfStockItem
		var subtotal int64
		for _, v := range locked {
			want := qty[v.ID]
			if v.Stock < want {
				short = append(short, OutOfStockItem{VariantID: v.ID, Requested: want, Available: v.Stock})
			}
			subtotal += v.Price * int64(want)
		}
		if len(short) > 0 {
			return &OutOfStockError{Items: short}
		}

		var vres voucher.Result
		code := voucher.NormalizeCode(in.VoucherCode)
		if code != "" {
			if vres, err = voucher.Claim(ctx, q, code, in.UserID, now, subtotal, shipCost); err != nil {
				return err
			}
		}
		totals, err := ComputeTotals(subtotal, vres.ItemDiscount, shipCost, vres.ShippingDiscount)
		if errors.Is(err, ErrInvalidTotals) {
			return &InputError{Code: "total_not_payable", Message: "Total pembayaran harus lebih dari nol"}
		}
		if err != nil {
			return err
		}

		if in.ExpectedTotal != nil && *in.ExpectedTotal != totals.Total {
			return &PriceChangedError{Total: totals.Total}
		}

		orderID, err := q.InsertOrder(ctx, gen.InsertOrderParams{
			UserID: in.UserID, CustomerEmail: in.Email, CustomerName: in.Name,
			RecipientName: in.Address.RecipientName, Phone: in.Address.Phone, Address: in.Address.Address,
			District: in.Address.District, City: in.Address.City, Province: in.Address.Province,
			PostalCode: in.Address.PostalCode, AreaID: pgtype.Text{String: in.Address.AreaID, Valid: in.Address.AreaID != ""},
			ShippingCourier: in.Courier, ShippingService: in.Service,
			Subtotal: totals.Subtotal, ItemDiscount: totals.ItemDiscount, ShippingCost: totals.ShippingCost,
			ShippingDiscount: totals.ShippingDiscount, Total: totals.Total,
			VoucherCode: pgtype.Text{String: vres.Voucher.Code, Valid: code != ""},
		})
		if err != nil {
			return err
		}
		changes := make([]inventory.Change, 0, len(locked))
		payItems := make([]payment.Item, 0, len(locked))
		for _, v := range locked {
			n := qty[v.ID]
			if _, err := q.InsertOrderItem(ctx, gen.InsertOrderItemParams{
				OrderID: orderID, VariantID: pgtype.Int8{Int64: v.ID, Valid: true}, ProductName: v.ProductName,
				Sku: v.Sku, Size: v.Size, Color: v.Color, ImageUrl: imageFor(v.Images, v.Color), UnitPrice: v.Price, Quantity: n,
			}); err != nil {
				return err
			}
			oid := orderID
			changes = append(changes, inventory.Change{VariantID: v.ID, Delta: -n, Reason: inventory.ReasonOrderReserved, OrderID: &oid})
			payItems = append(payItems, payment.Item{Name: v.ProductName, Price: v.Price, Quantity: int(n)})
		}
		if code != "" {
			if err := voucher.Record(ctx, q, vres, orderID, in.UserID); err != nil {
				return err
			}
		}
		expires := now.Add(s.PaymentTTL)
		paymentID, err := q.InsertPayment(ctx, gen.InsertPaymentParams{
			OrderID: orderID, Provider: in.PaymentProvider, Reference: reference, Amount: totals.Total,
			ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
		})
		if err != nil {
			return err
		}
		if err := inventory.ApplyAll(ctx, q, changes); err != nil {
			return err
		}
		if err := AddEvent(ctx, q, orderID, EventOrderCreated, map[string]any{"total": totals.Total, "voucherCode": vres.Voucher.Code}); err != nil {
			return err
		}
		res = CheckoutResult{OrderID: orderID, PaymentID: paymentID, Reference: reference, Total: totals.Total, ExpiresAt: expires, Items: payItems}
		return nil
	})
	if err != nil {
		return CheckoutResult{}, err
	}
	return res, nil
}
