// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: orders.sql

package gen

import (
	"context"
)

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
