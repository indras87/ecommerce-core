// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: webhooks.sql

package gen

import (
	"context"
)

const deleteWebhookEvent = `-- name: DeleteWebhookEvent :exec
DELETE FROM webhook_events WHERE provider = 'clerk' AND event_id = $1
`

func (q *Queries) DeleteWebhookEvent(ctx context.Context, eventID string) error {
	_, err := q.db.Exec(ctx, deleteWebhookEvent, eventID)
	return err
}

const insertWebhookEvent = `-- name: InsertWebhookEvent :execrows
INSERT INTO webhook_events (provider, event_id) VALUES ('clerk', $1)
ON CONFLICT DO NOTHING
`

func (q *Queries) InsertWebhookEvent(ctx context.Context, eventID string) (int64, error) {
	result, err := q.db.Exec(ctx, insertWebhookEvent, eventID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}
