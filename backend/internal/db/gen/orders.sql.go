// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: orders.sql

package gen

import (
	"context"
)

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
