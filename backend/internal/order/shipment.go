package order

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/shipping"
)

var (
	// ErrInvalidOrderState: order bukan paid saat pengiriman dibuat.
	ErrInvalidOrderState = errors.New("order: status order tidak mengizinkan aksi ini")
	// ErrShipmentExists: order sudah punya pengiriman.
	ErrShipmentExists = errors.New("order: pengiriman sudah ada")
)

// providerTimeout membatasi panggilan CreateShipment ke provider.
const providerTimeout = 15 * time.Second

// Shipment adalah hasil CreateShipment dan bentuk respons API.
type Shipment struct {
	OrderID        int64  `json:"orderId"`
	Courier        string `json:"courier"`
	Service        string `json:"service"`
	TrackingNumber string `json:"trackingNumber"`
	Status         string `json:"status"`
	// OrderStatus hanya diisi ShipmentOf.
	OrderStatus string `json:"-"`
}

// CreateShipment membuat pengiriman untuk order paid dan memajukan order ke shipped.
// Tiga langkah, urutan lock selalu order dulu (PLAN.md bagian 4, 8.6):
//  1. transaksi baca: kunci order, cek paid dan belum ada shipment, kumpulkan alamat dan item;
//  2. panggil provider DI LUAR transaksi;
//  3. transaksi tulis: kunci order lagi, cek ulang (admin lain bisa bertindak di sela-sela), insert shipment,
//     paid → shipped lewat Transition, event.
//
// Provider tidak punya operasi batal. Jika langkah 3 gagal setelah provider sukses, resi dicatat di log
// agar bisa ditangani manual.
func (s *Service) CreateShipment(ctx context.Context, orderID int64, prov shipping.Provider, origin shipping.Origin, adminID string) (Shipment, error) {
	// shortcut: penjaga ini hanya per proses, dua instance masih bisa memanggil provider dua kali; langkah 3
	// tetap menolak yang kedua. Upgrade jika dijalankan multi-instance (butuh kolom klaim di shipments).
	if _, busy := s.shipInflight.LoadOrStore(orderID, struct{}{}); busy {
		return Shipment{}, ErrShipmentExists
	}
	defer s.shipInflight.Delete(orderID)

	req, shipped, err := s.planShipment(ctx, orderID)
	if err != nil {
		return Shipment{}, err
	}
	req.Origin = origin

	pctx, cancel := context.WithTimeout(ctx, providerTimeout)
	res, err := prov.CreateShipment(pctx, req)
	cancel()
	if err != nil {
		return Shipment{}, fmt.Errorf("%w: %v", ErrShippingProvider, err)
	}
	if res.TrackingNumber == "" || shipping.Rank(res.Status) < 0 {
		return Shipment{}, fmt.Errorf("%w: jawaban provider tidak valid", ErrShippingProvider)
	}

	// Provider sudah menerima; selesaikan penyimpanan walau client memutus koneksi.
	out, err := s.saveShipment(context.WithoutCancel(ctx), orderID, prov.Name(), res, adminID)
	if err != nil {
		slog.Error("pengiriman dibuat di provider tetapi gagal disimpan", "orderId", orderID, "provider", prov.Name(),
			"trackingNumber", res.TrackingNumber, "error", err)
		return Shipment{}, err
	}
	s.sendMail(ctx, shipped(res.TrackingNumber))
	return out, nil
}

// planShipment: transaksi 1. Hanya membaca; lock dilepas sebelum provider dipanggil. Isi email dikumpulkan di
// sini supaya setelah provider sukses tidak ada lagi pembacaan yang bisa gagal; tinggal menunggu nomor resi.
func (s *Service) planShipment(ctx context.Context, orderID int64) (shipping.ShipmentRequest, func(tracking string) mail.Message, error) {
	var req shipping.ShipmentRequest
	var shipped func(string) mail.Message
	err := db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		o, err := lockPaidWithoutShipment(ctx, q, orderID)
		if err != nil {
			return err
		}
		items, err := q.ListOrderItems(ctx, orderID)
		if err != nil {
			return err
		}
		var ids []int64
		for _, it := range items {
			if it.VariantID.Valid {
				ids = append(ids, it.VariantID.Int64)
			}
		}
		weights := map[int64]int{}
		if len(ids) > 0 {
			vs, err := q.GetVariantsByIDs(ctx, gen.GetVariantsByIDsParams{At: pgtype.Timestamptz{Time: s.Clock(), Valid: true}, Ids: ids})
			if err != nil {
				return err
			}
			for _, v := range vs {
				weights[v.ID] = int(v.WeightGrams)
			}
		}
		req = shipping.ShipmentRequest{
			Reference: fmt.Sprintf("ORDER-%d", o.ID),
			Destination: shipping.Address{
				RecipientName: o.RecipientName, Phone: o.Phone, Address: o.Address, District: o.District,
				City: o.City, Province: o.Province, PostalCode: o.PostalCode, AreaID: o.AreaID.String,
			},
			Courier: o.ShippingCourier, Service: o.ShippingService,
		}
		var list []mail.Item
		for _, it := range items {
			req.Items = append(req.Items, shipping.Item{
				Name: it.ProductName, Value: it.UnitPrice, Quantity: int(it.Quantity), WeightGrams: weights[it.VariantID.Int64],
			})
			list = append(list, mailItem(it))
		}
		shipped = func(tracking string) mail.Message {
			return mail.OrderShipped(o.CustomerEmail, firstName(o.CustomerName), o.ID, o.ShippingCourier+" "+o.ShippingService,
				tracking, o.RecipientName+", "+o.City, list, fmt.Sprintf("%s/orders/%d", s.StoreURL, o.ID))
		}
		return nil
	})
	return req, shipped, err
}

// lockPaidWithoutShipment mengunci order lalu memastikan masih paid dan belum punya shipment.
// Dipakai di kedua transaksi supaya aturannya sama.
func lockPaidWithoutShipment(ctx context.Context, q *gen.Queries, orderID int64) (gen.Order, error) {
	o, err := q.GetOrderForUpdate(ctx, orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrOrderNotFound
	}
	if err != nil {
		return o, err
	}
	existing, err := q.ListShipmentByOrder(ctx, orderID)
	if err != nil {
		return o, err
	}
	if len(existing) > 0 {
		return o, ErrShipmentExists
	}
	if Status(o.Status) != Paid {
		return o, ErrInvalidOrderState
	}
	return o, nil
}

// saveShipment: transaksi 2.
func (s *Service) saveShipment(ctx context.Context, orderID int64, provider string, res shipping.Shipment, adminID string) (Shipment, error) {
	var out Shipment
	err := db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		o, err := lockPaidWithoutShipment(ctx, q, orderID)
		if err != nil {
			return err
		}
		if _, err := q.InsertShipment(ctx, gen.InsertShipmentParams{
			OrderID: orderID, Provider: provider, Courier: o.ShippingCourier, Service: o.ShippingService, Cost: o.ShippingCost,
			TrackingNumber: res.TrackingNumber, ProviderReference: pgtype.Text{String: res.ProviderRef, Valid: res.ProviderRef != ""},
			Status: string(res.Status),
		}); err != nil {
			return err
		}
		if err := Transition(Paid, Shipped); err != nil {
			return err
		}
		if err := q.SetOrderStatus(ctx, gen.SetOrderStatusParams{ID: orderID, Status: string(Shipped)}); err != nil {
			return err
		}
		if err := AddEvent(ctx, q, orderID, EventShipmentCreated, map[string]any{
			"trackingNumber": res.TrackingNumber, "courier": o.ShippingCourier, "service": o.ShippingService, "adminUserId": adminID,
		}); err != nil {
			return err
		}
		out = Shipment{OrderID: orderID, Courier: o.ShippingCourier, Service: o.ShippingService, TrackingNumber: res.TrackingNumber, Status: string(res.Status)}
		return nil
	})
	return out, err
}

// ShipmentOf mengembalikan pengiriman order; tidak ada (atau order tidak ada) → ErrShipmentNotFound.
func (s *Service) ShipmentOf(ctx context.Context, orderID int64) (Shipment, error) {
	q := gen.New(s.Pool)
	o, err := q.GetOrderByID(ctx, orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Shipment{}, ErrShipmentNotFound
	}
	if err != nil {
		return Shipment{}, err
	}
	rows, err := q.ListShipmentByOrder(ctx, orderID)
	if err != nil {
		return Shipment{}, err
	}
	if len(rows) == 0 {
		return Shipment{}, ErrShipmentNotFound
	}
	sh := rows[0]
	return Shipment{OrderID: orderID, Courier: sh.Courier, Service: sh.Service, TrackingNumber: sh.TrackingNumber, Status: sh.Status, OrderStatus: o.Status}, nil
}
