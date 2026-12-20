-- name: InsertWebhookEvent :execrows
INSERT INTO webhook_events (provider, event_id) VALUES ('clerk', $1)
ON CONFLICT DO NOTHING;

-- name: DeleteWebhookEvent :exec
DELETE FROM webhook_events WHERE provider = 'clerk' AND event_id = $1;
