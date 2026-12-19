-- name: InsertOrderEvent :exec
INSERT INTO order_events (order_id, event_type, data) VALUES (@order_id, @event_type, @data);
