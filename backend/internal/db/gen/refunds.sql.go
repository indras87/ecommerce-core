// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: refunds.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const addOrderRefundedAmount = `-- name: AddOrderRefundedAmount :exec
UPDATE orders SET refunded_amount = refunded_amount + $1, updated_at = now() WHERE id = $2
`

type AddOrderRefundedAmountParams struct {
	Amount int64
	ID     int64
}

func (q *Queries) AddOrderRefundedAmount(ctx context.Context, arg AddOrderRefundedAmountParams) error {
	_, err := q.db.Exec(ctx, addOrderRefundedAmount, arg.Amount, arg.ID)
	return err
}

const addRestockedQty = `-- name: AddRestockedQty :exec
UPDATE order_items SET restocked_qty = restocked_qty + $1 WHERE id = $2
`

type AddRestockedQtyParams struct {
	Quantity int32
	ID       int64
}

func (q *Queries) AddRestockedQty(ctx context.Context, arg AddRestockedQtyParams) error {
	_, err := q.db.Exec(ctx, addRestockedQty, arg.Quantity, arg.ID)
	return err
}

const countActiveRefundsByReturn = `-- name: CountActiveRefundsByReturn :one
SELECT count(*) FROM refunds WHERE return_request_id = $1 AND status IN ('pending', 'succeeded')
`

func (q *Queries) CountActiveRefundsByReturn(ctx context.Context, returnRequestID pgtype.Int8) (int64, error) {
	row := q.db.QueryRow(ctx, countActiveRefundsByReturn, returnRequestID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const getPendingRestockByOrderItem = `-- name: GetPendingRestockByOrderItem :many
SELECT ri.order_item_id, SUM(ri.quantity)::bigint AS quantity
FROM refund_items ri JOIN refunds r ON r.id = ri.refund_id
WHERE r.order_id = $1 AND r.status = 'pending'
GROUP BY ri.order_item_id
`

type GetPendingRestockByOrderItemRow struct {
	OrderItemID int64
	Quantity    int64
}

func (q *Queries) GetPendingRestockByOrderItem(ctx context.Context, orderID int64) ([]GetPendingRestockByOrderItemRow, error) {
	rows, err := q.db.Query(ctx, getPendingRestockByOrderItem, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GetPendingRestockByOrderItemRow{}
	for rows.Next() {
		var i GetPendingRestockByOrderItemRow
		if err := rows.Scan(&i.OrderItemID, &i.Quantity); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const getRefund = `-- name: GetRefund :one
SELECT id, order_id, payment_id, return_request_id, amount, reason, status, provider_reference, admin_user_id, created_at, updated_at FROM refunds WHERE id = $1
`

func (q *Queries) GetRefund(ctx context.Context, id int64) (Refund, error) {
	row := q.db.QueryRow(ctx, getRefund, id)
	var i Refund
	err := row.Scan(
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
	)
	return i, err
}

const getRefundByProviderRef = `-- name: GetRefundByProviderRef :one
SELECT r.id FROM refunds r JOIN payments p ON p.id = r.payment_id
WHERE p.provider = $1 AND r.provider_reference = $2
ORDER BY r.id LIMIT 1
`

type GetRefundByProviderRefParams struct {
	Provider          string
	ProviderReference pgtype.Text
}

func (q *Queries) GetRefundByProviderRef(ctx context.Context, arg GetRefundByProviderRefParams) (int64, error) {
	row := q.db.QueryRow(ctx, getRefundByProviderRef, arg.Provider, arg.ProviderReference)
	var id int64
	err := row.Scan(&id)
	return id, err
}

const getRefundForUpdate = `-- name: GetRefundForUpdate :one
SELECT id, order_id, payment_id, return_request_id, amount, reason, status, provider_reference, admin_user_id, created_at, updated_at FROM refunds WHERE id = $1 FOR UPDATE
`

func (q *Queries) GetRefundForUpdate(ctx context.Context, id int64) (Refund, error) {
	row := q.db.QueryRow(ctx, getRefundForUpdate, id)
	var i Refund
	err := row.Scan(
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
	)
	return i, err
}

const getReturnForUpdate = `-- name: GetReturnForUpdate :one
SELECT id, order_id, user_id, status, reason, description, photo_urls, admin_note, return_courier, return_tracking_number, requested_at, approved_at, rejected_at, shipped_back_at, received_at, refunded_at, cancelled_at, updated_at FROM return_requests WHERE id = $1 FOR UPDATE
`

func (q *Queries) GetReturnForUpdate(ctx context.Context, id int64) (ReturnRequest, error) {
	row := q.db.QueryRow(ctx, getReturnForUpdate, id)
	var i ReturnRequest
	err := row.Scan(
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
	)
	return i, err
}

const insertRefund = `-- name: InsertRefund :one
INSERT INTO refunds (order_id, payment_id, return_request_id, amount, reason, status, admin_user_id)
VALUES ($1, $2, $3, $4, $5, 'pending', $6)
RETURNING id, order_id, payment_id, return_request_id, amount, reason, status, provider_reference, admin_user_id, created_at, updated_at
`

type InsertRefundParams struct {
	OrderID         int64
	PaymentID       int64
	ReturnRequestID pgtype.Int8
	Amount          int64
	Reason          string
	AdminUserID     string
}

func (q *Queries) InsertRefund(ctx context.Context, arg InsertRefundParams) (Refund, error) {
	row := q.db.QueryRow(ctx, insertRefund,
		arg.OrderID,
		arg.PaymentID,
		arg.ReturnRequestID,
		arg.Amount,
		arg.Reason,
		arg.AdminUserID,
	)
	var i Refund
	err := row.Scan(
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
	)
	return i, err
}

const insertRefundItem = `-- name: InsertRefundItem :exec
INSERT INTO refund_items (refund_id, order_item_id, quantity) VALUES ($1, $2, $3)
`

type InsertRefundItemParams struct {
	RefundID    int64
	OrderItemID int64
	Quantity    int32
}

func (q *Queries) InsertRefundItem(ctx context.Context, arg InsertRefundItemParams) error {
	_, err := q.db.Exec(ctx, insertRefundItem, arg.RefundID, arg.OrderItemID, arg.Quantity)
	return err
}

const listRefundItemsForRestock = `-- name: ListRefundItemsForRestock :many
SELECT ri.order_item_id, ri.quantity, oi.variant_id
FROM refund_items ri JOIN order_items oi ON oi.id = ri.order_item_id
WHERE ri.refund_id = $1
ORDER BY oi.variant_id, ri.id
`

type ListRefundItemsForRestockRow struct {
	OrderItemID int64
	Quantity    int32
	VariantID   pgtype.Int8
}

func (q *Queries) ListRefundItemsForRestock(ctx context.Context, refundID int64) ([]ListRefundItemsForRestockRow, error) {
	rows, err := q.db.Query(ctx, listRefundItemsForRestock, refundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListRefundItemsForRestockRow{}
	for rows.Next() {
		var i ListRefundItemsForRestockRow
		if err := rows.Scan(&i.OrderItemID, &i.Quantity, &i.VariantID); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const markReturnRefunded = `-- name: MarkReturnRefunded :execrows
UPDATE return_requests SET status = 'refunded', refunded_at = now(), updated_at = now()
WHERE id = $1 AND status = 'received'
`

func (q *Queries) MarkReturnRefunded(ctx context.Context, id int64) (int64, error) {
	result, err := q.db.Exec(ctx, markReturnRefunded, id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const setPaymentRefundStatus = `-- name: SetPaymentRefundStatus :exec
UPDATE payments SET status = $1, updated_at = now() WHERE order_id = $2
`

type SetPaymentRefundStatusParams struct {
	Status  string
	OrderID int64
}

func (q *Queries) SetPaymentRefundStatus(ctx context.Context, arg SetPaymentRefundStatusParams) error {
	_, err := q.db.Exec(ctx, setPaymentRefundStatus, arg.Status, arg.OrderID)
	return err
}

const setRefundResult = `-- name: SetRefundResult :one
UPDATE refunds SET status = $1, provider_reference = COALESCE(NULLIF($2::text, ''), provider_reference), updated_at = now()
WHERE id = $3
RETURNING id, order_id, payment_id, return_request_id, amount, reason, status, provider_reference, admin_user_id, created_at, updated_at
`

type SetRefundResultParams struct {
	Status            string
	ProviderReference string
	ID                int64
}

// provider_reference kosong tidak menimpa nilai yang sudah ada.
func (q *Queries) SetRefundResult(ctx context.Context, arg SetRefundResultParams) (Refund, error) {
	row := q.db.QueryRow(ctx, setRefundResult, arg.Status, arg.ProviderReference, arg.ID)
	var i Refund
	err := row.Scan(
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
	)
	return i, err
}

const sumRefundsByOrder = `-- name: SumRefundsByOrder :one
SELECT COALESCE(SUM(amount) FILTER (WHERE status = 'succeeded'), 0)::bigint AS succeeded,
       COALESCE(SUM(amount) FILTER (WHERE status = 'pending'), 0)::bigint AS pending
FROM refunds WHERE order_id = $1
`

type SumRefundsByOrderRow struct {
	Succeeded int64
	Pending   int64
}

// Jumlah refund succeeded dan pending terpisah; keduanya mengurangi sisa yang bisa direfund.
func (q *Queries) SumRefundsByOrder(ctx context.Context, orderID int64) (SumRefundsByOrderRow, error) {
	row := q.db.QueryRow(ctx, sumRefundsByOrder, orderID)
	var i SumRefundsByOrderRow
	err := row.Scan(&i.Succeeded, &i.Pending)
	return i, err
}
