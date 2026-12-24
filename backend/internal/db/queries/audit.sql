-- name: InsertAudit :exec
INSERT INTO admin_audit (admin_id, admin_email, action, target, payload) VALUES (@admin_id, @admin_email, @action, @target, @payload);

-- name: ListAudit :many
SELECT * FROM admin_audit ORDER BY created_at DESC, id DESC LIMIT @lim OFFSET @off;

-- name: CountAudit :one
SELECT count(*) FROM admin_audit;
