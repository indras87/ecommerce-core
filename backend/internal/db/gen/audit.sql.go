// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: audit.sql

package gen

import (
	"context"
)

const countAudit = `-- name: CountAudit :one
SELECT count(*) FROM admin_audit
`

func (q *Queries) CountAudit(ctx context.Context) (int64, error) {
	row := q.db.QueryRow(ctx, countAudit)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const insertAudit = `-- name: InsertAudit :exec
INSERT INTO admin_audit (admin_id, admin_email, action, target, payload) VALUES ($1, $2, $3, $4, $5)
`

type InsertAuditParams struct {
	AdminID    string
	AdminEmail string
	Action     string
	Target     string
	Payload    []byte
}

func (q *Queries) InsertAudit(ctx context.Context, arg InsertAuditParams) error {
	_, err := q.db.Exec(ctx, insertAudit,
		arg.AdminID,
		arg.AdminEmail,
		arg.Action,
		arg.Target,
		arg.Payload,
	)
	return err
}

const listAudit = `-- name: ListAudit :many
SELECT id, admin_id, admin_email, action, target, payload, created_at FROM admin_audit ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $1
`

type ListAuditParams struct {
	Off int32
	Lim int32
}

func (q *Queries) ListAudit(ctx context.Context, arg ListAuditParams) ([]AdminAudit, error) {
	rows, err := q.db.Query(ctx, listAudit, arg.Off, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []AdminAudit{}
	for rows.Next() {
		var i AdminAudit
		if err := rows.Scan(
			&i.ID,
			&i.AdminID,
			&i.AdminEmail,
			&i.Action,
			&i.Target,
			&i.Payload,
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
