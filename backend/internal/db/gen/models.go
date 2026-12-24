// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1

package gen

import (
	"github.com/jackc/pgx/v5/pgtype"
)

type AdminAudit struct {
	ID         int64
	AdminID    string
	AdminEmail string
	Action     string
	Target     string
	Payload    []byte
	CreatedAt  pgtype.Timestamptz
}

type Banner struct {
	ID           int64
	Slot         string
	Heading      string
	Label        string
	Title        string
	Body         string
	ImageUrl     string
	Image2Url    string
	ImageAlt     string
	ButtonLabel  string
	LinkUrl      string
	Button2Label string
	Link2Url     string
	ProductID    pgtype.Int8
	SortOrder    int32
	IsActive     bool
	CreatedAt    pgtype.Timestamptz
	UpdatedAt    pgtype.Timestamptz
}

type Category struct {
	ID        int64
	Name      string
	Slug      string
	CreatedAt pgtype.Timestamptz
	SizeGuide string
}

type InventoryMovement struct {
	ID              int64
	VariantID       int64
	Delta           int32
	StockAfter      int32
	Reason          string
	OrderID         pgtype.Int8
	ReturnRequestID pgtype.Int8
	AdminUserID     pgtype.Text
	Note            pgtype.Text
	CreatedAt       pgtype.Timestamptz
}

type Order struct {
	ID               int64
	UserID           string
	CustomerEmail    string
	CustomerName     string
	Status           string
	RecipientName    string
	Phone            string
	Address          string
	District         string
	City             string
	Province         string
	PostalCode       string
	AreaID           pgtype.Text
	ShippingCourier  string
	ShippingService  string
	Subtotal         int64
	ItemDiscount     int64
	ShippingCost     int64
	ShippingDiscount int64
	Total            int64
	RefundedAmount   int64
	VoucherCode      pgtype.Text
	DeliveredAt      pgtype.Timestamptz
	CreatedAt        pgtype.Timestamptz
	UpdatedAt        pgtype.Timestamptz
}

type OrderEvent struct {
	ID        int64
	OrderID   int64
	EventType string
	Data      []byte
	CreatedAt pgtype.Timestamptz
}

type OrderItem struct {
	ID           int64
	OrderID      int64
	VariantID    pgtype.Int8
	ProductName  string
	Sku          string
	Size         string
	Color        string
	ImageUrl     string
	UnitPrice    int64
	Quantity     int32
	RestockedQty int32
}

type Payment struct {
	ID                int64
	OrderID           int64
	Provider          string
	Reference         string
	ProviderReference pgtype.Text
	Status            string
	Amount            int64
	RedirectUrl       pgtype.Text
	ExpiresAt         pgtype.Timestamptz
	PaidAt            pgtype.Timestamptz
	RawPayload        []byte
	CreatedAt         pgtype.Timestamptz
	UpdatedAt         pgtype.Timestamptz
}

type Product struct {
	ID               int64
	Name             string
	Slug             string
	ShortDescription string
	Description      string
	CategoryID       int64
	WeightGrams      int32
	Images           []byte
	CreatedAt        pgtype.Timestamptz
	UpdatedAt        pgtype.Timestamptz
	Photos           []byte
	SalePercent      pgtype.Int2
	SaleStartsAt     pgtype.Timestamptz
	SaleEndsAt       pgtype.Timestamptz
}

type ProductReview struct {
	ID          int64
	OrderItemID int64
	ProductID   pgtype.Int8
	AuthorName  string
	Rating      int16
	Body        string
	PhotoUrls   []string
	Reply       string
	HiddenAt    pgtype.Timestamptz
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
}

type ProductVariant struct {
	ID        int64
	ProductID int64
	Sku       string
	Size      string
	Color     string
	Price     int64
	Stock     int32
	CreatedAt pgtype.Timestamptz
	UpdatedAt pgtype.Timestamptz
}

type Refund struct {
	ID                int64
	OrderID           int64
	PaymentID         int64
	ReturnRequestID   pgtype.Int8
	Amount            int64
	Reason            string
	Status            string
	ProviderReference pgtype.Text
	AdminUserID       string
	CreatedAt         pgtype.Timestamptz
	UpdatedAt         pgtype.Timestamptz
}

type RefundItem struct {
	ID          int64
	RefundID    int64
	OrderItemID int64
	Quantity    int32
}

type ReturnRequest struct {
	ID                   int64
	OrderID              int64
	UserID               string
	Status               string
	Reason               string
	Description          string
	PhotoUrls            []string
	AdminNote            pgtype.Text
	ReturnCourier        pgtype.Text
	ReturnTrackingNumber pgtype.Text
	RequestedAt          pgtype.Timestamptz
	ApprovedAt           pgtype.Timestamptz
	RejectedAt           pgtype.Timestamptz
	ShippedBackAt        pgtype.Timestamptz
	ReceivedAt           pgtype.Timestamptz
	RefundedAt           pgtype.Timestamptz
	CancelledAt          pgtype.Timestamptz
	UpdatedAt            pgtype.Timestamptz
}

type ReturnRequestItem struct {
	ID              int64
	ReturnRequestID int64
	OrderItemID     int64
	Quantity        int32
	Restock         bool
}

type SeedRun struct {
	Name  string
	RanAt pgtype.Timestamptz
}

type Shipment struct {
	ID                int64
	OrderID           int64
	Provider          string
	Courier           string
	Service           string
	Cost              int64
	TrackingNumber    string
	ProviderReference pgtype.Text
	Status            string
	CreatedAt         pgtype.Timestamptz
	UpdatedAt         pgtype.Timestamptz
}

type StockAlert struct {
	ID        int64
	VariantID int64
	UserID    string
	Email     string
	Name      string
	CreatedAt pgtype.Timestamptz
	SentAt    pgtype.Timestamptz
}

type Voucher struct {
	ID           int64
	Code         string
	Type         string
	Value        int64
	MaxDiscount  pgtype.Int8
	MinSubtotal  int64
	StartsAt     pgtype.Timestamptz
	EndsAt       pgtype.Timestamptz
	UsageLimit   pgtype.Int4
	PerUserLimit pgtype.Int4
	IsActive     bool
	CreatedAt    pgtype.Timestamptz
	UpdatedAt    pgtype.Timestamptz
}

type VoucherRedemption struct {
	ID             int64
	VoucherID      int64
	OrderID        int64
	UserID         string
	DiscountAmount int64
	ReleasedAt     pgtype.Timestamptz
	CreatedAt      pgtype.Timestamptz
}

type WebhookEvent struct {
	Provider    string
	EventID     string
	ProcessedAt pgtype.Timestamptz
}

type Wishlist struct {
	UserID    string
	ProductID int64
	CreatedAt pgtype.Timestamptz
}
