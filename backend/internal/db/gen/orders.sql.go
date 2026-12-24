// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: orders.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const countOrdersAdmin = `-- name: CountOrdersAdmin :one
SELECT count(*) FROM orders
WHERE ($1::text = '' OR status = $1::text)
  AND ($2::text = '' OR id = $3::bigint OR customer_email ILIKE '%' || $2::text || '%')
`

type CountOrdersAdminParams struct {
	Status string
	QEmail string
	QID    int64
}

func (q *Queries) CountOrdersAdmin(ctx context.Context, arg CountOrdersAdminParams) (int64, error) {
	row := q.db.QueryRow(ctx, countOrdersAdmin, arg.Status, arg.QEmail, arg.QID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const countOrdersByUser = `-- name: CountOrdersByUser :one
SELECT count(*) FROM orders WHERE user_id = $1
`

func (q *Queries) CountOrdersByUser(ctx context.Context, userID string) (int64, error) {
	row := q.db.QueryRow(ctx, countOrdersByUser, userID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const exportOrders = `-- name: ExportOrders :many
SELECT o.id, o.created_at, o.status, o.recipient_name, o.customer_email, o.phone, o.address, o.district, o.city, o.province, o.postal_code,
  o.subtotal, o.item_discount, o.shipping_discount, o.shipping_cost, o.total, o.refunded_amount, o.voucher_code,
  o.shipping_courier, o.shipping_service, COALESCE(s.tracking_number, '')::text AS tracking_number
FROM orders o LEFT JOIN shipments s ON s.order_id = o.id
WHERE o.created_at >= $1 AND o.created_at < $2
  AND ($3::text = '' OR o.status = $3::text)
  AND ($4::text = '' OR o.id = $5::bigint OR o.customer_email ILIKE '%' || $4::text || '%')
ORDER BY o.created_at, o.id LIMIT $6
`

type ExportOrdersParams struct {
	FromAt pgtype.Timestamptz
	ToAt   pgtype.Timestamptz
	Status string
	QEmail string
	QID    int64
	Lim    int32
}

type ExportOrdersRow struct {
	ID               int64
	CreatedAt        pgtype.Timestamptz
	Status           string
	RecipientName    string
	CustomerEmail    string
	Phone            string
	Address          string
	District         string
	City             string
	Province         string
	PostalCode       string
	Subtotal         int64
	ItemDiscount     int64
	ShippingDiscount int64
	ShippingCost     int64
	Total            int64
	RefundedAmount   int64
	VoucherCode      pgtype.Text
	ShippingCourier  string
	ShippingService  string
	TrackingNumber   string
}

// Untuk ekspor CSV. from_at inklusif, to_at eksklusif; saringan sama dengan ListOrdersAdmin.
func (q *Queries) ExportOrders(ctx context.Context, arg ExportOrdersParams) ([]ExportOrdersRow, error) {
	rows, err := q.db.Query(ctx, exportOrders,
		arg.FromAt,
		arg.ToAt,
		arg.Status,
		arg.QEmail,
		arg.QID,
		arg.Lim,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ExportOrdersRow{}
	for rows.Next() {
		var i ExportOrdersRow
		if err := rows.Scan(
			&i.ID,
			&i.CreatedAt,
			&i.Status,
			&i.RecipientName,
			&i.CustomerEmail,
			&i.Phone,
			&i.Address,
			&i.District,
			&i.City,
			&i.Province,
			&i.PostalCode,
			&i.Subtotal,
			&i.ItemDiscount,
			&i.ShippingDiscount,
			&i.ShippingCost,
			&i.Total,
			&i.RefundedAmount,
			&i.VoucherCode,
			&i.ShippingCourier,
			&i.ShippingService,
			&i.TrackingNumber,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const getOrderByID = `-- name: GetOrderByID :one
SELECT id, user_id, customer_email, customer_name, status, recipient_name, phone, address, district, city, province, postal_code, area_id, shipping_courier, shipping_service, subtotal, item_discount, shipping_cost, shipping_discount, total, refunded_amount, voucher_code, delivered_at, created_at, updated_at FROM orders WHERE id = $1
`

func (q *Queries) GetOrderByID(ctx context.Context, id int64) (Order, error) {
	row := q.db.QueryRow(ctx, getOrderByID, id)
	var i Order
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CustomerEmail,
		&i.CustomerName,
		&i.Status,
		&i.RecipientName,
		&i.Phone,
		&i.Address,
		&i.District,
		&i.City,
		&i.Province,
		&i.PostalCode,
		&i.AreaID,
		&i.ShippingCourier,
		&i.ShippingService,
		&i.Subtotal,
		&i.ItemDiscount,
		&i.ShippingCost,
		&i.ShippingDiscount,
		&i.Total,
		&i.RefundedAmount,
		&i.VoucherCode,
		&i.DeliveredAt,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const getOrderByIDAndUser = `-- name: GetOrderByIDAndUser :one
SELECT id, user_id, customer_email, customer_name, status, recipient_name, phone, address, district, city, province, postal_code, area_id, shipping_courier, shipping_service, subtotal, item_discount, shipping_cost, shipping_discount, total, refunded_amount, voucher_code, delivered_at, created_at, updated_at FROM orders WHERE id = $1 AND user_id = $2
`

type GetOrderByIDAndUserParams struct {
	ID     int64
	UserID string
}

func (q *Queries) GetOrderByIDAndUser(ctx context.Context, arg GetOrderByIDAndUserParams) (Order, error) {
	row := q.db.QueryRow(ctx, getOrderByIDAndUser, arg.ID, arg.UserID)
	var i Order
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CustomerEmail,
		&i.CustomerName,
		&i.Status,
		&i.RecipientName,
		&i.Phone,
		&i.Address,
		&i.District,
		&i.City,
		&i.Province,
		&i.PostalCode,
		&i.AreaID,
		&i.ShippingCourier,
		&i.ShippingService,
		&i.Subtotal,
		&i.ItemDiscount,
		&i.ShippingCost,
		&i.ShippingDiscount,
		&i.Total,
		&i.RefundedAmount,
		&i.VoucherCode,
		&i.DeliveredAt,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const getOrderForUpdate = `-- name: GetOrderForUpdate :one
SELECT id, user_id, customer_email, customer_name, status, recipient_name, phone, address, district, city, province, postal_code, area_id, shipping_courier, shipping_service, subtotal, item_discount, shipping_cost, shipping_discount, total, refunded_amount, voucher_code, delivered_at, created_at, updated_at FROM orders WHERE id = $1 FOR UPDATE
`

func (q *Queries) GetOrderForUpdate(ctx context.Context, id int64) (Order, error) {
	row := q.db.QueryRow(ctx, getOrderForUpdate, id)
	var i Order
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.CustomerEmail,
		&i.CustomerName,
		&i.Status,
		&i.RecipientName,
		&i.Phone,
		&i.Address,
		&i.District,
		&i.City,
		&i.Province,
		&i.PostalCode,
		&i.AreaID,
		&i.ShippingCourier,
		&i.ShippingService,
		&i.Subtotal,
		&i.ItemDiscount,
		&i.ShippingCost,
		&i.ShippingDiscount,
		&i.Total,
		&i.RefundedAmount,
		&i.VoucherCode,
		&i.DeliveredAt,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const getPaymentByOrder = `-- name: GetPaymentByOrder :one
SELECT id, order_id, provider, reference, provider_reference, status, amount, redirect_url, expires_at, paid_at, raw_payload, created_at, updated_at FROM payments WHERE order_id = $1
`

func (q *Queries) GetPaymentByOrder(ctx context.Context, orderID int64) (Payment, error) {
	row := q.db.QueryRow(ctx, getPaymentByOrder, orderID)
	var i Payment
	err := row.Scan(
		&i.ID,
		&i.OrderID,
		&i.Provider,
		&i.Reference,
		&i.ProviderReference,
		&i.Status,
		&i.Amount,
		&i.RedirectUrl,
		&i.ExpiresAt,
		&i.PaidAt,
		&i.RawPayload,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const getPaymentByReference = `-- name: GetPaymentByReference :one
SELECT id, order_id, provider, reference, provider_reference, status, amount, redirect_url, expires_at, paid_at, raw_payload, created_at, updated_at FROM payments WHERE provider = $1 AND reference = $2
`

type GetPaymentByReferenceParams struct {
	Provider  string
	Reference string
}

func (q *Queries) GetPaymentByReference(ctx context.Context, arg GetPaymentByReferenceParams) (Payment, error) {
	row := q.db.QueryRow(ctx, getPaymentByReference, arg.Provider, arg.Reference)
	var i Payment
	err := row.Scan(
		&i.ID,
		&i.OrderID,
		&i.Provider,
		&i.Reference,
		&i.ProviderReference,
		&i.Status,
		&i.Amount,
		&i.RedirectUrl,
		&i.ExpiresAt,
		&i.PaidAt,
		&i.RawPayload,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const getPaymentForUpdate = `-- name: GetPaymentForUpdate :one
SELECT id, order_id, provider, reference, provider_reference, status, amount, redirect_url, expires_at, paid_at, raw_payload, created_at, updated_at FROM payments WHERE id = $1 FOR UPDATE
`

func (q *Queries) GetPaymentForUpdate(ctx context.Context, id int64) (Payment, error) {
	row := q.db.QueryRow(ctx, getPaymentForUpdate, id)
	var i Payment
	err := row.Scan(
		&i.ID,
		&i.OrderID,
		&i.Provider,
		&i.Reference,
		&i.ProviderReference,
		&i.Status,
		&i.Amount,
		&i.RedirectUrl,
		&i.ExpiresAt,
		&i.PaidAt,
		&i.RawPayload,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const getShipmentByTracking = `-- name: GetShipmentByTracking :one
SELECT id, order_id, provider, courier, service, cost, tracking_number, provider_reference, status, created_at, updated_at FROM shipments WHERE provider = $1 AND tracking_number = $2
`

type GetShipmentByTrackingParams struct {
	Provider       string
	TrackingNumber string
}

func (q *Queries) GetShipmentByTracking(ctx context.Context, arg GetShipmentByTrackingParams) (Shipment, error) {
	row := q.db.QueryRow(ctx, getShipmentByTracking, arg.Provider, arg.TrackingNumber)
	var i Shipment
	err := row.Scan(
		&i.ID,
		&i.OrderID,
		&i.Provider,
		&i.Courier,
		&i.Service,
		&i.Cost,
		&i.TrackingNumber,
		&i.ProviderReference,
		&i.Status,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const getShipmentForUpdate = `-- name: GetShipmentForUpdate :one
SELECT id, order_id, provider, courier, service, cost, tracking_number, provider_reference, status, created_at, updated_at FROM shipments WHERE id = $1 FOR UPDATE
`

func (q *Queries) GetShipmentForUpdate(ctx context.Context, id int64) (Shipment, error) {
	row := q.db.QueryRow(ctx, getShipmentForUpdate, id)
	var i Shipment
	err := row.Scan(
		&i.ID,
		&i.OrderID,
		&i.Provider,
		&i.Courier,
		&i.Service,
		&i.Cost,
		&i.TrackingNumber,
		&i.ProviderReference,
		&i.Status,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const insertOrder = `-- name: InsertOrder :one
INSERT INTO orders (user_id, customer_email, customer_name, status, recipient_name, phone, address, district, city,
  province, postal_code, area_id, shipping_courier, shipping_service, subtotal, item_discount, shipping_cost,
  shipping_discount, total, voucher_code)
VALUES ($1, $2, $3, 'pending_payment', $4, $5, $6, $7, $8,
  $9, $10, $11, $12, $13, $14, $15, $16,
  $17, $18, $19)
RETURNING id
`

type InsertOrderParams struct {
	UserID           string
	CustomerEmail    string
	CustomerName     string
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
	VoucherCode      pgtype.Text
}

func (q *Queries) InsertOrder(ctx context.Context, arg InsertOrderParams) (int64, error) {
	row := q.db.QueryRow(ctx, insertOrder,
		arg.UserID,
		arg.CustomerEmail,
		arg.CustomerName,
		arg.RecipientName,
		arg.Phone,
		arg.Address,
		arg.District,
		arg.City,
		arg.Province,
		arg.PostalCode,
		arg.AreaID,
		arg.ShippingCourier,
		arg.ShippingService,
		arg.Subtotal,
		arg.ItemDiscount,
		arg.ShippingCost,
		arg.ShippingDiscount,
		arg.Total,
		arg.VoucherCode,
	)
	var id int64
	err := row.Scan(&id)
	return id, err
}

const insertOrderEvent = `-- name: InsertOrderEvent :exec
INSERT INTO order_events (order_id, event_type, data) VALUES ($1, $2, $3)
`

type InsertOrderEventParams struct {
	OrderID   int64
	EventType string
	Data      []byte
}

func (q *Queries) InsertOrderEvent(ctx context.Context, arg InsertOrderEventParams) error {
	_, err := q.db.Exec(ctx, insertOrderEvent, arg.OrderID, arg.EventType, arg.Data)
	return err
}

const insertOrderItem = `-- name: InsertOrderItem :one
INSERT INTO order_items (order_id, variant_id, product_name, sku, size, color, image_url, unit_price, quantity)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id
`

type InsertOrderItemParams struct {
	OrderID     int64
	VariantID   pgtype.Int8
	ProductName string
	Sku         string
	Size        string
	Color       string
	ImageUrl    string
	UnitPrice   int64
	Quantity    int32
}

func (q *Queries) InsertOrderItem(ctx context.Context, arg InsertOrderItemParams) (int64, error) {
	row := q.db.QueryRow(ctx, insertOrderItem,
		arg.OrderID,
		arg.VariantID,
		arg.ProductName,
		arg.Sku,
		arg.Size,
		arg.Color,
		arg.ImageUrl,
		arg.UnitPrice,
		arg.Quantity,
	)
	var id int64
	err := row.Scan(&id)
	return id, err
}

const insertPayment = `-- name: InsertPayment :one
INSERT INTO payments (order_id, provider, reference, status, amount, expires_at)
VALUES ($1, $2, $3, 'pending', $4, $5)
RETURNING id
`

type InsertPaymentParams struct {
	OrderID   int64
	Provider  string
	Reference string
	Amount    int64
	ExpiresAt pgtype.Timestamptz
}

func (q *Queries) InsertPayment(ctx context.Context, arg InsertPaymentParams) (int64, error) {
	row := q.db.QueryRow(ctx, insertPayment,
		arg.OrderID,
		arg.Provider,
		arg.Reference,
		arg.Amount,
		arg.ExpiresAt,
	)
	var id int64
	err := row.Scan(&id)
	return id, err
}

const insertShipment = `-- name: InsertShipment :one
INSERT INTO shipments (order_id, provider, courier, service, cost, tracking_number, provider_reference, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id
`

type InsertShipmentParams struct {
	OrderID           int64
	Provider          string
	Courier           string
	Service           string
	Cost              int64
	TrackingNumber    string
	ProviderReference pgtype.Text
	Status            string
}

func (q *Queries) InsertShipment(ctx context.Context, arg InsertShipmentParams) (int64, error) {
	row := q.db.QueryRow(ctx, insertShipment,
		arg.OrderID,
		arg.Provider,
		arg.Courier,
		arg.Service,
		arg.Cost,
		arg.TrackingNumber,
		arg.ProviderReference,
		arg.Status,
	)
	var id int64
	err := row.Scan(&id)
	return id, err
}

const listExpiredPendingOrders = `-- name: ListExpiredPendingOrders :many
SELECT o.id FROM orders o JOIN payments p ON p.order_id = o.id
WHERE o.status = 'pending_payment' AND p.status = 'pending' AND p.expires_at < $1
ORDER BY p.expires_at LIMIT 50 FOR UPDATE OF o SKIP LOCKED
`

func (q *Queries) ListExpiredPendingOrders(ctx context.Context, now pgtype.Timestamptz) ([]int64, error) {
	rows, err := q.db.Query(ctx, listExpiredPendingOrders, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		items = append(items, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listItemsForExport = `-- name: ListItemsForExport :many
SELECT order_id, product_name, size, color, quantity FROM order_items WHERE order_id = ANY($1::bigint[]) ORDER BY order_id, id
`

type ListItemsForExportRow struct {
	OrderID     int64
	ProductName string
	Size        string
	Color       string
	Quantity    int32
}

func (q *Queries) ListItemsForExport(ctx context.Context, ids []int64) ([]ListItemsForExportRow, error) {
	rows, err := q.db.Query(ctx, listItemsForExport, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListItemsForExportRow{}
	for rows.Next() {
		var i ListItemsForExportRow
		if err := rows.Scan(
			&i.OrderID,
			&i.ProductName,
			&i.Size,
			&i.Color,
			&i.Quantity,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listOrderEvents = `-- name: ListOrderEvents :many
SELECT id, order_id, event_type, data, created_at FROM order_events WHERE order_id = $1 ORDER BY created_at, id
`

func (q *Queries) ListOrderEvents(ctx context.Context, orderID int64) ([]OrderEvent, error) {
	rows, err := q.db.Query(ctx, listOrderEvents, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []OrderEvent{}
	for rows.Next() {
		var i OrderEvent
		if err := rows.Scan(
			&i.ID,
			&i.OrderID,
			&i.EventType,
			&i.Data,
			&i.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listOrderItems = `-- name: ListOrderItems :many
SELECT id, order_id, variant_id, product_name, sku, size, color, image_url, unit_price, quantity, restocked_qty FROM order_items WHERE order_id = $1 ORDER BY id
`

func (q *Queries) ListOrderItems(ctx context.Context, orderID int64) ([]OrderItem, error) {
	rows, err := q.db.Query(ctx, listOrderItems, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []OrderItem{}
	for rows.Next() {
		var i OrderItem
		if err := rows.Scan(
			&i.ID,
			&i.OrderID,
			&i.VariantID,
			&i.ProductName,
			&i.Sku,
			&i.Size,
			&i.Color,
			&i.ImageUrl,
			&i.UnitPrice,
			&i.Quantity,
			&i.RestockedQty,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listOrdersAdmin = `-- name: ListOrdersAdmin :many
SELECT id, status, customer_email, total, created_at FROM orders
WHERE ($1::text = '' OR status = $1::text)
  AND ($2::text = '' OR id = $3::bigint OR customer_email ILIKE '%' || $2::text || '%')
ORDER BY created_at DESC, id DESC LIMIT $5 OFFSET $4
`

type ListOrdersAdminParams struct {
	Status string
	QEmail string
	QID    int64
	Off    int32
	Lim    int32
}

type ListOrdersAdminRow struct {
	ID            int64
	Status        string
	CustomerEmail string
	Total         int64
	CreatedAt     pgtype.Timestamptz
}

// status kosong = semua. q_email kosong = tanpa pencarian; selain itu cocok id persis (q_id, 0 = bukan angka)
// atau email ILIKE (q_email sudah di-escape pemanggil).
func (q *Queries) ListOrdersAdmin(ctx context.Context, arg ListOrdersAdminParams) ([]ListOrdersAdminRow, error) {
	rows, err := q.db.Query(ctx, listOrdersAdmin,
		arg.Status,
		arg.QEmail,
		arg.QID,
		arg.Off,
		arg.Lim,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListOrdersAdminRow{}
	for rows.Next() {
		var i ListOrdersAdminRow
		if err := rows.Scan(
			&i.ID,
			&i.Status,
			&i.CustomerEmail,
			&i.Total,
			&i.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listOrdersByUser = `-- name: ListOrdersByUser :many
SELECT o.id, o.status, o.total, o.created_at,
  COALESCE((SELECT SUM(i.quantity) FROM order_items i WHERE i.order_id = o.id), 0)::bigint AS item_count,
  (SELECT count(*) FROM order_items i JOIN product_variants v ON v.id = i.variant_id
   WHERE i.order_id = o.id AND o.status = 'delivered'
     AND NOT EXISTS (SELECT 1 FROM product_reviews r WHERE r.order_item_id = i.id)) AS to_review
FROM orders o WHERE o.user_id = $1
ORDER BY o.created_at DESC, o.id DESC LIMIT $3 OFFSET $2
`

type ListOrdersByUserParams struct {
	UserID string
	Off    int32
	Lim    int32
}

type ListOrdersByUserRow struct {
	ID        int64
	Status    string
	Total     int64
	CreatedAt pgtype.Timestamptz
	ItemCount int64
	ToReview  int64
}

func (q *Queries) ListOrdersByUser(ctx context.Context, arg ListOrdersByUserParams) ([]ListOrdersByUserRow, error) {
	rows, err := q.db.Query(ctx, listOrdersByUser, arg.UserID, arg.Off, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListOrdersByUserRow{}
	for rows.Next() {
		var i ListOrdersByUserRow
		if err := rows.Scan(
			&i.ID,
			&i.Status,
			&i.Total,
			&i.CreatedAt,
			&i.ItemCount,
			&i.ToReview,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listRecentAddresses = `-- name: ListRecentAddresses :many
SELECT recipient_name, phone, address, district, city, province, postal_code FROM (
  SELECT DISTINCT ON (lower(o.recipient_name), o.phone, lower(o.address), o.postal_code)
    o.id, o.recipient_name, o.phone, o.address, o.district, o.city, o.province, o.postal_code, o.created_at
  FROM orders o WHERE o.user_id = $1
  ORDER BY lower(o.recipient_name), o.phone, lower(o.address), o.postal_code, o.created_at DESC, o.id DESC
) t ORDER BY created_at DESC, id DESC LIMIT 5
`

type ListRecentAddressesRow struct {
	RecipientName string
	Phone         string
	Address       string
	District      string
	City          string
	Province      string
	PostalCode    string
}

// Alamat dari pesanan sebelumnya, terbaru dulu, tanpa duplikat.
func (q *Queries) ListRecentAddresses(ctx context.Context, userID string) ([]ListRecentAddressesRow, error) {
	rows, err := q.db.Query(ctx, listRecentAddresses, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListRecentAddressesRow{}
	for rows.Next() {
		var i ListRecentAddressesRow
		if err := rows.Scan(
			&i.RecipientName,
			&i.Phone,
			&i.Address,
			&i.District,
			&i.City,
			&i.Province,
			&i.PostalCode,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listRefundsByOrder = `-- name: ListRefundsByOrder :many
SELECT id, order_id, payment_id, return_request_id, amount, reason, status, provider_reference, admin_user_id, created_at, updated_at FROM refunds WHERE order_id = $1 ORDER BY created_at, id
`

func (q *Queries) ListRefundsByOrder(ctx context.Context, orderID int64) ([]Refund, error) {
	rows, err := q.db.Query(ctx, listRefundsByOrder, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Refund{}
	for rows.Next() {
		var i Refund
		if err := rows.Scan(
			&i.ID,
			&i.OrderID,
			&i.PaymentID,
			&i.ReturnRequestID,
			&i.Amount,
			&i.Reason,
			&i.Status,
			&i.ProviderReference,
			&i.AdminUserID,
			&i.CreatedAt,
			&i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listReturnsByOrder = `-- name: ListReturnsByOrder :many
SELECT id, order_id, user_id, status, reason, description, photo_urls, admin_note, return_courier, return_tracking_number, requested_at, approved_at, rejected_at, shipped_back_at, received_at, refunded_at, cancelled_at, updated_at FROM return_requests WHERE order_id = $1 ORDER BY requested_at, id
`

func (q *Queries) ListReturnsByOrder(ctx context.Context, orderID int64) ([]ReturnRequest, error) {
	rows, err := q.db.Query(ctx, listReturnsByOrder, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ReturnRequest{}
	for rows.Next() {
		var i ReturnRequest
		if err := rows.Scan(
			&i.ID,
			&i.OrderID,
			&i.UserID,
			&i.Status,
			&i.Reason,
			&i.Description,
			&i.PhotoUrls,
			&i.AdminNote,
			&i.ReturnCourier,
			&i.ReturnTrackingNumber,
			&i.RequestedAt,
			&i.ApprovedAt,
			&i.RejectedAt,
			&i.ShippedBackAt,
			&i.ReceivedAt,
			&i.RefundedAt,
			&i.CancelledAt,
			&i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listShipmentByOrder = `-- name: ListShipmentByOrder :many
SELECT id, order_id, provider, courier, service, cost, tracking_number, provider_reference, status, created_at, updated_at FROM shipments WHERE order_id = $1
`

func (q *Queries) ListShipmentByOrder(ctx context.Context, orderID int64) ([]Shipment, error) {
	rows, err := q.db.Query(ctx, listShipmentByOrder, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Shipment{}
	for rows.Next() {
		var i Shipment
		if err := rows.Scan(
			&i.ID,
			&i.OrderID,
			&i.Provider,
			&i.Courier,
			&i.Service,
			&i.Cost,
			&i.TrackingNumber,
			&i.ProviderReference,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const lockVariantsForCheckout = `-- name: LockVariantsForCheckout :many
SELECT v.id, v.sku, v.size, v.color, sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, $1::timestamptz)::bigint AS price, v.stock, p.name AS product_name, p.images
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE v.id = ANY($2::bigint[])
ORDER BY v.id
FOR UPDATE OF v
`

type LockVariantsForCheckoutParams struct {
	At  pgtype.Timestamptz
	Ids []int64
}

type LockVariantsForCheckoutRow struct {
	ID          int64
	Sku         string
	Size        string
	Color       string
	Price       int64
	Stock       int32
	ProductName string
	Images      []byte
}

// Urutan id naik wajib (aturan urutan lock); hanya baris varian yang dikunci.
func (q *Queries) LockVariantsForCheckout(ctx context.Context, arg LockVariantsForCheckoutParams) ([]LockVariantsForCheckoutRow, error) {
	rows, err := q.db.Query(ctx, lockVariantsForCheckout, arg.At, arg.Ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []LockVariantsForCheckoutRow{}
	for rows.Next() {
		var i LockVariantsForCheckoutRow
		if err := rows.Scan(
			&i.ID,
			&i.Sku,
			&i.Size,
			&i.Color,
			&i.Price,
			&i.Stock,
			&i.ProductName,
			&i.Images,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const setOrderDelivered = `-- name: SetOrderDelivered :exec
UPDATE orders SET status = 'delivered', delivered_at = $1, updated_at = now() WHERE id = $2
`

type SetOrderDeliveredParams struct {
	DeliveredAt pgtype.Timestamptz
	ID          int64
}

func (q *Queries) SetOrderDelivered(ctx context.Context, arg SetOrderDeliveredParams) error {
	_, err := q.db.Exec(ctx, setOrderDelivered, arg.DeliveredAt, arg.ID)
	return err
}

const setOrderStatus = `-- name: SetOrderStatus :exec
UPDATE orders SET status = $1, updated_at = now() WHERE id = $2
`

type SetOrderStatusParams struct {
	Status string
	ID     int64
}

func (q *Queries) SetOrderStatus(ctx context.Context, arg SetOrderStatusParams) error {
	_, err := q.db.Exec(ctx, setOrderStatus, arg.Status, arg.ID)
	return err
}

const setPaymentProviderInfo = `-- name: SetPaymentProviderInfo :exec
UPDATE payments SET redirect_url = $1, provider_reference = $2, updated_at = now()
WHERE id = $3
`

type SetPaymentProviderInfoParams struct {
	RedirectUrl       pgtype.Text
	ProviderReference pgtype.Text
	ID                int64
}

func (q *Queries) SetPaymentProviderInfo(ctx context.Context, arg SetPaymentProviderInfoParams) error {
	_, err := q.db.Exec(ctx, setPaymentProviderInfo, arg.RedirectUrl, arg.ProviderReference, arg.ID)
	return err
}

const setPaymentStatusByOrder = `-- name: SetPaymentStatusByOrder :exec
UPDATE payments SET status = $1, updated_at = now() WHERE order_id = $2 AND status = 'pending'
`

type SetPaymentStatusByOrderParams struct {
	Status  string
	OrderID int64
}

func (q *Queries) SetPaymentStatusByOrder(ctx context.Context, arg SetPaymentStatusByOrderParams) error {
	_, err := q.db.Exec(ctx, setPaymentStatusByOrder, arg.Status, arg.OrderID)
	return err
}

const updatePaymentPaid = `-- name: UpdatePaymentPaid :exec
UPDATE payments SET status = 'paid', paid_at = $1, raw_payload = $2, updated_at = now() WHERE id = $3
`

type UpdatePaymentPaidParams struct {
	PaidAt     pgtype.Timestamptz
	RawPayload []byte
	ID         int64
}

func (q *Queries) UpdatePaymentPaid(ctx context.Context, arg UpdatePaymentPaidParams) error {
	_, err := q.db.Exec(ctx, updatePaymentPaid, arg.PaidAt, arg.RawPayload, arg.ID)
	return err
}

const updateShipmentStatus = `-- name: UpdateShipmentStatus :exec
UPDATE shipments SET status = $1, updated_at = now() WHERE id = $2
`

type UpdateShipmentStatusParams struct {
	Status string
	ID     int64
}

func (q *Queries) UpdateShipmentStatus(ctx context.Context, arg UpdateShipmentStatusParams) error {
	_, err := q.db.Exec(ctx, updateShipmentStatus, arg.Status, arg.ID)
	return err
}
