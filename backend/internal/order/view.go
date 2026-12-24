package order

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
)

type ViewItem struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	SKU       string `json:"sku"`
	Size      string `json:"size"`
	Color     string `json:"color"`
	Image     string `json:"image"`
	Price     int64  `json:"price"`
	Quantity  int32  `json:"quantity"`
	ProductID *int64 `json:"productId"` // nil: produknya sudah dihapus
	// Review nil: belum diulas. Reviewable: boleh diberi ulasan atau diubah sekarang.
	Review     *ViewReview `json:"review"`
	Reviewable bool        `json:"reviewable"`
}

// ViewReview adalah ulasan pembeli sendiri; Hidden berarti disembunyikan toko.
type ViewReview struct {
	Rating    int32    `json:"rating"`
	Body      string   `json:"body"`
	PhotoURLs []string `json:"photoUrls"`
	Hidden    bool     `json:"hidden"`
}

type ViewAddress struct {
	RecipientName string `json:"recipientName"`
	Phone         string `json:"phone"`
	Address       string `json:"address"`
	District      string `json:"district"`
	City          string `json:"city"`
	Province      string `json:"province"`
	PostalCode    string `json:"postalCode"`
}

type ViewShipment struct {
	Courier        string `json:"courier"`
	Service        string `json:"service"`
	TrackingNumber string `json:"trackingNumber"`
	Status         string `json:"status"`
}

// ViewPayment: RedirectURL hanya terisi saat pembayaran masih pending.
type ViewPayment struct {
	Status      string    `json:"status"`
	ExpiresAt   time.Time `json:"expiresAt"`
	RedirectURL *string   `json:"redirectUrl"`
}

type ViewRefund struct {
	ID        int64     `json:"id"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"createdAt"`
}

type ViewReturn struct {
	ID        int64     `json:"id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type ViewEvent struct {
	Type      string          `json:"type"`
	Data      json.RawMessage `json:"data"`
	CreatedAt time.Time       `json:"createdAt"`
}

// View adalah detail order untuk pelanggan.
type View struct {
	ID               int64         `json:"id"`
	Status           string        `json:"status"`
	CreatedAt        time.Time     `json:"createdAt"`
	DeliveredAt      *time.Time    `json:"deliveredAt"`
	Items            []ViewItem    `json:"items"`
	Subtotal         int64         `json:"subtotal"`
	ItemDiscount     int64         `json:"itemDiscount"`
	ShippingCost     int64         `json:"shippingCost"`
	ShippingDiscount int64         `json:"shippingDiscount"`
	Total            int64         `json:"total"`
	RefundedAmount   int64         `json:"refundedAmount"`
	VoucherCode      *string       `json:"voucherCode"`
	Address          ViewAddress   `json:"address"`
	Shipment         *ViewShipment `json:"shipment"`
	Payment          *ViewPayment  `json:"payment"`
	Refunds          []ViewRefund  `json:"refunds"`
	Returns          []ViewReturn  `json:"returns"`
	Events           []ViewEvent   `json:"events"`
	ReturnEligible   bool          `json:"returnEligible"`
	ReturnDeadline   *time.Time    `json:"returnDeadline"`
	ReviewerName     string        `json:"reviewerName"` // nama yang tampil di ulasan
}

// Summary adalah satu baris daftar order pelanggan.
type Summary struct {
	ID        int64     `json:"id"`
	Status    string    `json:"status"`
	Total     int64     `json:"total"`
	ItemCount int64     `json:"itemCount"`
	ToReview  int64     `json:"toReview"` // barang yang sudah diterima dan belum diulas
	CreatedAt time.Time `json:"createdAt"`
}

// PaymentStatus adalah respons status pembayaran untuk pelanggan.
type PaymentStatus struct {
	OrderID     int64     `json:"orderId"`
	Status      string    `json:"status"`
	Amount      int64     `json:"amount"`
	ExpiresAt   time.Time `json:"expiresAt"`
	RedirectURL *string   `json:"redirectUrl"`
	// Provider dan Reference hanya untuk pengecekan status di server.
	Provider  string `json:"-"`
	Reference string `json:"-"`
}

func utc(t pgtype.Timestamptz) time.Time { return t.Time.UTC() }

func utcPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

// pendingRedirect menyembunyikan redirect_url kecuali pembayaran masih pending.
func pendingRedirect(p gen.Payment) *string {
	if p.Status != "pending" {
		return nil
	}
	return textPtr(p.RedirectUrl)
}

// ListUserOrders mengembalikan order milik userID, terbaru dulu. Filter user ada di SQL.
func (s *Service) ListUserOrders(ctx context.Context, userID string, limit, offset int) ([]Summary, int64, error) {
	q := gen.New(s.Pool)
	rows, err := q.ListOrdersByUser(ctx, gen.ListOrdersByUserParams{UserID: userID, Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.CountOrdersByUser(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Summary, len(rows))
	for i, r := range rows {
		out[i] = Summary{ID: r.ID, Status: r.Status, Total: r.Total, ItemCount: r.ItemCount, ToReview: r.ToReview, CreatedAt: utc(r.CreatedAt)}
	}
	return out, total, nil
}

// UserOrderView memuat detail order. Order milik user lain atau yang tidak ada menghasilkan ErrOrderNotFound.
// Seluruh pembacaan memakai satu snapshot agar status, item, event dan retur konsisten.
func (s *Service) UserOrderView(ctx context.Context, userID string, orderID int64) (*View, error) {
	var v *View
	err := withReadTx(ctx, s, func(q *gen.Queries) error {
		o, err := q.GetOrderByIDAndUser(ctx, gen.GetOrderByIDAndUserParams{ID: orderID, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		v, err = s.buildView(ctx, q, o)
		if err == nil {
			scrubAdminData(v.Events)
		}
		return err
	})
	return v, err
}

// scrubAdminData membuang kunci berawalan "admin" (adminUserId, adminNote, ...) dari data event.
// Konvensi: data internal admin di order_events selalu memakai kunci berawalan "admin".
func scrubAdminData(events []ViewEvent) {
	for i, e := range events {
		var m map[string]json.RawMessage
		if json.Unmarshal(e.Data, &m) != nil {
			events[i].Data = json.RawMessage("{}")
			continue
		}
		for k := range m {
			if strings.HasPrefix(strings.ToLower(k), "admin") {
				delete(m, k)
			}
		}
		events[i].Data, _ = json.Marshal(m)
	}
}

// UserPaymentStatus mengembalikan status pembayaran order milik userID.
func (s *Service) UserPaymentStatus(ctx context.Context, userID string, orderID int64) (*PaymentStatus, error) {
	q := gen.New(s.Pool)
	o, err := q.GetOrderByIDAndUser(ctx, gen.GetOrderByIDAndUserParams{ID: orderID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	p, err := q.GetPaymentByOrder(ctx, o.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	return &PaymentStatus{OrderID: o.ID, Status: p.Status, Amount: p.Amount, ExpiresAt: utc(p.ExpiresAt), RedirectURL: pendingRedirect(p), Provider: p.Provider, Reference: p.Reference}, nil
}

// AdminSummary adalah satu baris daftar order untuk admin.
type AdminSummary struct {
	ID            int64     `json:"id"`
	Status        string    `json:"status"`
	CustomerEmail string    `json:"customerEmail"`
	Total         int64     `json:"total"`
	CreatedAt     time.Time `json:"createdAt"`
}

// AdminPayment menambahkan provider dan referensi ke ViewPayment.
type AdminPayment struct {
	ViewPayment
	Provider  string `json:"provider"`
	Reference string `json:"reference"`
}

// AdminView adalah View ditambah data pelanggan dan sisa refund. Payment di sini menimpa View.Payment
// saat di-encode ke JSON (field terluar menang).
type AdminView struct {
	View
	CustomerEmail    string        `json:"customerEmail"`
	CustomerName     string        `json:"customerName"`
	UserID           string        `json:"userId"`
	RefundableAmount int64         `json:"refundableAmount"`
	Payment          *AdminPayment `json:"payment"`
}

// ListAdminOrders mengembalikan semua order, terbaru dulu. status kosong = semua. q yang seluruhnya angka
// dicocokkan sebagai id persis; q apa pun juga dicocokkan ke email (ILIKE, karakter khusus di-escape).
func (s *Service) ListAdminOrders(ctx context.Context, status, q string, limit, offset int) ([]AdminSummary, int64, error) {
	q = strings.TrimSpace(q)
	var qID int64
	if q != "" {
		qID, _ = strconv.ParseInt(q, 10, 64) // bukan angka atau meluap → 0, tidak ada order berid 0
	}
	qe := catalog.EscapeLike(q)
	qr := gen.New(s.Pool)
	rows, err := qr.ListOrdersAdmin(ctx, gen.ListOrdersAdminParams{Status: status, QEmail: qe, QID: qID, Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := qr.CountOrdersAdmin(ctx, gen.CountOrdersAdminParams{Status: status, QEmail: qe, QID: qID})
	if err != nil {
		return nil, 0, err
	}
	out := make([]AdminSummary, len(rows))
	for i, r := range rows {
		out[i] = AdminSummary{ID: r.ID, Status: r.Status, CustomerEmail: r.CustomerEmail, Total: r.Total, CreatedAt: utc(r.CreatedAt)}
	}
	return out, total, nil
}

// AdminOrderView memuat detail order tanpa batas kepemilikan. Tidak ada → ErrOrderNotFound.
func (s *Service) AdminOrderView(ctx context.Context, orderID int64) (*AdminView, error) {
	var v *AdminView
	err := withReadTx(ctx, s, func(q *gen.Queries) error {
		o, err := q.GetOrderByID(ctx, orderID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		base, err := s.buildView(ctx, q, o)
		if err != nil {
			return err
		}
		// Sisa = total − refund succeeded − refund pending (failed tidak dihitung).
		remaining := o.Total
		for _, r := range base.Refunds {
			if r.Status == "succeeded" || r.Status == "pending" {
				remaining -= r.Amount
			}
		}
		v = &AdminView{View: *base, CustomerEmail: o.CustomerEmail, CustomerName: o.CustomerName, UserID: o.UserID, RefundableAmount: max(remaining, 0)}
		p, err := q.GetPaymentByOrder(ctx, o.ID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err == nil {
			v.Payment = &AdminPayment{ViewPayment: *base.Payment, Provider: p.Provider, Reference: p.Reference}
		}
		return nil
	})
	return v, err
}

func withReadTx(ctx context.Context, s *Service, fn func(q *gen.Queries) error) error {
	tx, err := s.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // transaksi baca saja
	return fn(gen.New(tx))
}

func (s *Service) buildView(ctx context.Context, q *gen.Queries, o gen.Order) (*View, error) {
	v := &View{
		ID: o.ID, Status: o.Status, CreatedAt: utc(o.CreatedAt), DeliveredAt: utcPtr(o.DeliveredAt),
		Subtotal: o.Subtotal, ItemDiscount: o.ItemDiscount, ShippingCost: o.ShippingCost, ShippingDiscount: o.ShippingDiscount,
		Total: o.Total, RefundedAmount: o.RefundedAmount, VoucherCode: textPtr(o.VoucherCode),
		Address:      ViewAddress{o.RecipientName, o.Phone, o.Address, o.District, o.City, o.Province, o.PostalCode},
		ReviewerName: ReviewerName(o.CustomerName),
		Items:        []ViewItem{}, Refunds: []ViewRefund{}, Returns: []ViewReturn{}, Events: []ViewEvent{},
	}
	items, err := q.ListOrderItems(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	reviews, err := q.ListOrderItemReviews(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	for i, it := range items {
		vi := ViewItem{ID: it.ID, Name: it.ProductName, SKU: it.Sku, Size: it.Size, Color: it.Color, Image: it.ImageUrl, Price: it.UnitPrice, Quantity: it.Quantity}
		r := reviews[i] // kedua query urut id barang yang sama, dalam satu snapshot
		if r.Rating > 0 {
			vi.Review = &ViewReview{Rating: r.Rating, Body: r.Body, PhotoURLs: r.PhotoUrls, Hidden: r.Hidden}
		}
		if r.ProductID != 0 {
			vi.ProductID = &r.ProductID
		}
		vi.Reviewable = Status(o.Status) == Delivered && (r.ProductID != 0 || r.Rating > 0)
		v.Items = append(v.Items, vi)
	}
	shipments, err := q.ListShipmentByOrder(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	if len(shipments) > 0 {
		sh := shipments[0]
		v.Shipment = &ViewShipment{Courier: sh.Courier, Service: sh.Service, TrackingNumber: sh.TrackingNumber, Status: sh.Status}
	}
	p, err := q.GetPaymentByOrder(ctx, o.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err == nil {
		v.Payment = &ViewPayment{Status: p.Status, ExpiresAt: utc(p.ExpiresAt), RedirectURL: pendingRedirect(p)}
	}
	refunds, err := q.ListRefundsByOrder(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	for _, r := range refunds {
		v.Refunds = append(v.Refunds, ViewRefund{ID: r.ID, Amount: r.Amount, Status: r.Status, Reason: r.Reason, CreatedAt: utc(r.CreatedAt)})
	}
	returns, err := q.ListReturnsByOrder(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	activeReturn := false
	for _, r := range returns {
		v.Returns = append(v.Returns, ViewReturn{ID: r.ID, Status: r.Status, CreatedAt: utc(r.RequestedAt)})
		switch r.Status { // sama dengan indeks unik retur aktif
		case "requested", "approved", "shipped_back", "received":
			activeReturn = true
		}
	}
	events, err := q.ListOrderEvents(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	for _, e := range events {
		data := json.RawMessage(e.Data)
		if len(data) == 0 {
			data = json.RawMessage("{}")
		}
		v.Events = append(v.Events, ViewEvent{Type: e.EventType, Data: data, CreatedAt: utc(e.CreatedAt)})
	}
	if o.DeliveredAt.Valid {
		deadline := o.DeliveredAt.Time.Add(time.Duration(s.ReturnWindowDays) * 24 * time.Hour).UTC()
		v.ReturnDeadline = &deadline
		v.ReturnEligible = Status(o.Status) == Delivered && !s.Clock().After(deadline) && !activeReturn
	}
	return v, nil
}
