// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: stock_alerts.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const addStockAlert = `-- name: AddStockAlert :exec
INSERT INTO stock_alerts (variant_id, user_id, email, name) VALUES ($1, $2, $3, $4)
ON CONFLICT (variant_id, user_id) WHERE sent_at IS NULL DO NOTHING
`

type AddStockAlertParams struct {
	VariantID int64
	UserID    string
	Email     string
	Name      string
}

func (q *Queries) AddStockAlert(ctx context.Context, arg AddStockAlertParams) error {
	_, err := q.db.Exec(ctx, addStockAlert,
		arg.VariantID,
		arg.UserID,
		arg.Email,
		arg.Name,
	)
	return err
}

const claimRestockAlerts = `-- name: ClaimRestockAlerts :many
UPDATE stock_alerts a SET sent_at = $1
FROM product_variants v JOIN products p ON p.id = v.product_id
WHERE a.variant_id = v.id AND a.id IN (
  SELECT s.id FROM stock_alerts s JOIN product_variants sv ON sv.id = s.variant_id
  WHERE s.sent_at IS NULL AND sv.stock > 0 ORDER BY s.id LIMIT 50 FOR UPDATE OF s SKIP LOCKED)
RETURNING a.email, a.name, p.id AS product_id, p.name AS product_name, p.images, v.size, v.color
`

type ClaimRestockAlertsRow struct {
	Email       string
	Name        string
	ProductID   int64
	ProductName string
	Images      []byte
	Size        string
	Color       string
}

// Ditandai terkirim sebelum email dikirim: paling banyak satu email per permintaan. SKIP LOCKED mencegah
// dua proses mengambil baris yang sama.
func (q *Queries) ClaimRestockAlerts(ctx context.Context, sentAt pgtype.Timestamptz) ([]ClaimRestockAlertsRow, error) {
	rows, err := q.db.Query(ctx, claimRestockAlerts, sentAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ClaimRestockAlertsRow{}
	for rows.Next() {
		var i ClaimRestockAlertsRow
		if err := rows.Scan(
			&i.Email,
			&i.Name,
			&i.ProductID,
			&i.ProductName,
			&i.Images,
			&i.Size,
			&i.Color,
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

const countWaitingAlerts = `-- name: CountWaitingAlerts :one
SELECT count(*) FROM stock_alerts WHERE user_id = $1 AND sent_at IS NULL AND variant_id <> $2
`

type CountWaitingAlertsParams struct {
	UserID          string
	ExceptVariantID int64
}

func (q *Queries) CountWaitingAlerts(ctx context.Context, arg CountWaitingAlertsParams) (int64, error) {
	row := q.db.QueryRow(ctx, countWaitingAlerts, arg.UserID, arg.ExceptVariantID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const getVariantStock = `-- name: GetVariantStock :one
SELECT stock FROM product_variants WHERE id = $1
`

func (q *Queries) GetVariantStock(ctx context.Context, id int64) (int32, error) {
	row := q.db.QueryRow(ctx, getVariantStock, id)
	var stock int32
	err := row.Scan(&stock)
	return stock, err
}
