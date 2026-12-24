// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: wishlist.sql

package gen

import (
	"context"
)

const addWishlist = `-- name: AddWishlist :exec
INSERT INTO wishlists (user_id, product_id) VALUES ($1, $2) ON CONFLICT DO NOTHING
`

type AddWishlistParams struct {
	UserID    string
	ProductID int64
}

func (q *Queries) AddWishlist(ctx context.Context, arg AddWishlistParams) error {
	_, err := q.db.Exec(ctx, addWishlist, arg.UserID, arg.ProductID)
	return err
}

const countWishlist = `-- name: CountWishlist :one
SELECT count(*) FROM wishlists WHERE user_id = $1 AND product_id <> $2
`

type CountWishlistParams struct {
	UserID          string
	ExceptProductID int64
}

func (q *Queries) CountWishlist(ctx context.Context, arg CountWishlistParams) (int64, error) {
	row := q.db.QueryRow(ctx, countWishlist, arg.UserID, arg.ExceptProductID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const isWishlisted = `-- name: IsWishlisted :one
SELECT EXISTS (SELECT 1 FROM wishlists WHERE user_id = $1 AND product_id = $2)
`

type IsWishlistedParams struct {
	UserID    string
	ProductID int64
}

func (q *Queries) IsWishlisted(ctx context.Context, arg IsWishlistedParams) (bool, error) {
	row := q.db.QueryRow(ctx, isWishlisted, arg.UserID, arg.ProductID)
	var exists bool
	err := row.Scan(&exists)
	return exists, err
}

const removeWishlist = `-- name: RemoveWishlist :exec
DELETE FROM wishlists WHERE user_id = $1 AND product_id = $2
`

type RemoveWishlistParams struct {
	UserID    string
	ProductID int64
}

func (q *Queries) RemoveWishlist(ctx context.Context, arg RemoveWishlistParams) error {
	_, err := q.db.Exec(ctx, removeWishlist, arg.UserID, arg.ProductID)
	return err
}
