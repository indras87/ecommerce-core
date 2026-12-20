// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: returns.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const countReturnsAdmin = `-- name: CountReturnsAdmin :one
SELECT count(*) FROM return_requests WHERE ($1::text = '' OR status = $1::text)
`

func (q *Queries) CountReturnsAdmin(ctx context.Context, status string) (int64, error) {
	row := q.db.QueryRow(ctx, countReturnsAdmin, status)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const countReturnsByUser = `-- name: CountReturnsByUser :one
SELECT count(*) FROM return_requests WHERE user_id = $1
`

func (q *Queries) CountReturnsByUser(ctx context.Context, userID string) (int64, error) {
	row := q.db.QueryRow(ctx, countReturnsByUser, userID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const getReturnByID = `-- name: GetReturnByID :one
SELECT id, order_id, user_id, status, reason, description, photo_urls, admin_note, return_courier, return_tracking_number, requested_at, approved_at, rejected_at, shipped_back_at, received_at, refunded_at, cancelled_at, updated_at FROM return_requests WHERE id = $1
`

func (q *Queries) GetReturnByID(ctx context.Context, id int64) (ReturnRequest, error) {
	row := q.db.QueryRow(ctx, getReturnByID, id)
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

const getReturnByIDAndUser = `-- name: GetReturnByIDAndUser :one
SELECT id, order_id, user_id, status, reason, description, photo_urls, admin_note, return_courier, return_tracking_number, requested_at, approved_at, rejected_at, shipped_back_at, received_at, refunded_at, cancelled_at, updated_at FROM return_requests WHERE id = $1 AND user_id = $2
`

type GetReturnByIDAndUserParams struct {
	ID     int64
	UserID string
}

func (q *Queries) GetReturnByIDAndUser(ctx context.Context, arg GetReturnByIDAndUserParams) (ReturnRequest, error) {
	row := q.db.QueryRow(ctx, getReturnByIDAndUser, arg.ID, arg.UserID)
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

const insertReturn = `-- name: InsertReturn :one
INSERT INTO return_requests (order_id, user_id, status, reason, description, photo_urls)
VALUES ($1, $2, 'requested', $3, $4, $5::text[])
RETURNING id
`

type InsertReturnParams struct {
	OrderID     int64
	UserID      string
	Reason      string
	Description string
	PhotoUrls   []string
}

func (q *Queries) InsertReturn(ctx context.Context, arg InsertReturnParams) (int64, error) {
	row := q.db.QueryRow(ctx, insertReturn,
		arg.OrderID,
		arg.UserID,
		arg.Reason,
		arg.Description,
		arg.PhotoUrls,
	)
	var id int64
	err := row.Scan(&id)
	return id, err
}

const insertReturnItem = `-- name: InsertReturnItem :exec
INSERT INTO return_request_items (return_request_id, order_item_id, quantity) VALUES ($1, $2, $3)
`

type InsertReturnItemParams struct {
	ReturnRequestID int64
	OrderItemID     int64
	Quantity        int32
}

func (q *Queries) InsertReturnItem(ctx context.Context, arg InsertReturnItemParams) error {
	_, err := q.db.Exec(ctx, insertReturnItem, arg.ReturnRequestID, arg.OrderItemID, arg.Quantity)
	return err
}

const listReturnItemsDetail = `-- name: ListReturnItemsDetail :many
SELECT ri.id, ri.order_item_id, ri.quantity, ri.restock, oi.product_name, oi.size, oi.color, oi.unit_price, oi.variant_id
FROM return_request_items ri JOIN order_items oi ON oi.id = ri.order_item_id
WHERE ri.return_request_id = $1
ORDER BY ri.id
`

type ListReturnItemsDetailRow struct {
	ID          int64
	OrderItemID int64
	Quantity    int32
	Restock     bool
	ProductName string
	Size        string
	Color       string
	UnitPrice   int64
	VariantID   pgtype.Int8
}

func (q *Queries) ListReturnItemsDetail(ctx context.Context, returnRequestID int64) ([]ListReturnItemsDetailRow, error) {
	rows, err := q.db.Query(ctx, listReturnItemsDetail, returnRequestID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListReturnItemsDetailRow{}
	for rows.Next() {
		var i ListReturnItemsDetailRow
		if err := rows.Scan(
			&i.ID,
			&i.OrderItemID,
			&i.Quantity,
			&i.Restock,
			&i.ProductName,
			&i.Size,
			&i.Color,
			&i.UnitPrice,
			&i.VariantID,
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

const listReturnsAdmin = `-- name: ListReturnsAdmin :many
SELECT rr.id, rr.order_id, o.customer_email, rr.status, rr.reason, rr.requested_at
FROM return_requests rr JOIN orders o ON o.id = rr.order_id
WHERE ($1::text = '' OR rr.status = $1::text)
ORDER BY rr.requested_at DESC, rr.id DESC LIMIT $3 OFFSET $2
`

type ListReturnsAdminParams struct {
	Status string
	Off    int32
	Lim    int32
}

type ListReturnsAdminRow struct {
	ID            int64
	OrderID       int64
	CustomerEmail string
	Status        string
	Reason        string
	RequestedAt   pgtype.Timestamptz
}

// status kosong = semua.
func (q *Queries) ListReturnsAdmin(ctx context.Context, arg ListReturnsAdminParams) ([]ListReturnsAdminRow, error) {
	rows, err := q.db.Query(ctx, listReturnsAdmin, arg.Status, arg.Off, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListReturnsAdminRow{}
	for rows.Next() {
		var i ListReturnsAdminRow
		if err := rows.Scan(
			&i.ID,
			&i.OrderID,
			&i.CustomerEmail,
			&i.Status,
			&i.Reason,
			&i.RequestedAt,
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

const listReturnsByUser = `-- name: ListReturnsByUser :many
SELECT id, order_id, status, reason, requested_at FROM return_requests
WHERE user_id = $1 ORDER BY requested_at DESC, id DESC LIMIT $3 OFFSET $2
`

type ListReturnsByUserParams struct {
	UserID string
	Off    int32
	Lim    int32
}

type ListReturnsByUserRow struct {
	ID          int64
	OrderID     int64
	Status      string
	Reason      string
	RequestedAt pgtype.Timestamptz
}

func (q *Queries) ListReturnsByUser(ctx context.Context, arg ListReturnsByUserParams) ([]ListReturnsByUserRow, error) {
	rows, err := q.db.Query(ctx, listReturnsByUser, arg.UserID, arg.Off, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListReturnsByUserRow{}
	for rows.Next() {
		var i ListReturnsByUserRow
		if err := rows.Scan(
			&i.ID,
			&i.OrderID,
			&i.Status,
			&i.Reason,
			&i.RequestedAt,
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

const markReturnApproved = `-- name: MarkReturnApproved :execrows
UPDATE return_requests SET status = 'approved', approved_at = now(), admin_note = NULLIF($1::text, ''), updated_at = now()
WHERE id = $2 AND status = 'requested'
`

type MarkReturnApprovedParams struct {
	Note string
	ID   int64
}

func (q *Queries) MarkReturnApproved(ctx context.Context, arg MarkReturnApprovedParams) (int64, error) {
	result, err := q.db.Exec(ctx, markReturnApproved, arg.Note, arg.ID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const markReturnCancelled = `-- name: MarkReturnCancelled :execrows

UPDATE return_requests SET status = 'cancelled', cancelled_at = now(), updated_at = now() WHERE id = $1 AND status = 'requested'
`

// Perubahan status bersyarat (WHERE status = dari); 0 baris berarti status sudah berubah.
func (q *Queries) MarkReturnCancelled(ctx context.Context, id int64) (int64, error) {
	result, err := q.db.Exec(ctx, markReturnCancelled, id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const markReturnReceived = `-- name: MarkReturnReceived :execrows
UPDATE return_requests SET status = 'received', received_at = now(), updated_at = now() WHERE id = $1 AND status = 'shipped_back'
`

func (q *Queries) MarkReturnReceived(ctx context.Context, id int64) (int64, error) {
	result, err := q.db.Exec(ctx, markReturnReceived, id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const markReturnRejected = `-- name: MarkReturnRejected :execrows
UPDATE return_requests SET status = 'rejected', rejected_at = now(), admin_note = $1::text, updated_at = now()
WHERE id = $2 AND status = 'requested'
`

type MarkReturnRejectedParams struct {
	Note string
	ID   int64
}

func (q *Queries) MarkReturnRejected(ctx context.Context, arg MarkReturnRejectedParams) (int64, error) {
	result, err := q.db.Exec(ctx, markReturnRejected, arg.Note, arg.ID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const markReturnShippedBack = `-- name: MarkReturnShippedBack :execrows
UPDATE return_requests SET status = 'shipped_back', shipped_back_at = now(), return_courier = $1, return_tracking_number = $2, updated_at = now()
WHERE id = $3 AND status = 'approved'
`

type MarkReturnShippedBackParams struct {
	Courier        pgtype.Text
	TrackingNumber pgtype.Text
	ID             int64
}

func (q *Queries) MarkReturnShippedBack(ctx context.Context, arg MarkReturnShippedBackParams) (int64, error) {
	result, err := q.db.Exec(ctx, markReturnShippedBack, arg.Courier, arg.TrackingNumber, arg.ID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const setReturnItemRestock = `-- name: SetReturnItemRestock :exec
UPDATE return_request_items SET restock = $1 WHERE id = $2
`

type SetReturnItemRestockParams struct {
	Restock bool
	ID      int64
}

func (q *Queries) SetReturnItemRestock(ctx context.Context, arg SetReturnItemRestockParams) error {
	_, err := q.db.Exec(ctx, setReturnItemRestock, arg.Restock, arg.ID)
	return err
}

const sumReturnedQtyByOrderItem = `-- name: SumReturnedQtyByOrderItem :many
SELECT rri.order_item_id, SUM(rri.quantity)::bigint AS quantity
FROM return_request_items rri JOIN return_requests rr ON rr.id = rri.return_request_id
WHERE rr.order_id = $1 AND rr.status NOT IN ('rejected', 'cancelled')
GROUP BY rri.order_item_id
`

type SumReturnedQtyByOrderItemRow struct {
	OrderItemID int64
	Quantity    int64
}

// Jumlah yang sudah diajukan per item: retur rejected dan cancelled tidak dihitung.
func (q *Queries) SumReturnedQtyByOrderItem(ctx context.Context, orderID int64) ([]SumReturnedQtyByOrderItemRow, error) {
	rows, err := q.db.Query(ctx, sumReturnedQtyByOrderItem, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SumReturnedQtyByOrderItemRow{}
	for rows.Next() {
		var i SumReturnedQtyByOrderItemRow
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
