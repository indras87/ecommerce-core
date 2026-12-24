// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: reviews.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const countProductReviews = `-- name: CountProductReviews :one
SELECT count(*) FROM product_reviews r
WHERE r.product_id = $1 AND r.hidden_at IS NULL
  AND CASE $2::text WHEN 'photos' THEN cardinality(r.photo_urls) > 0 WHEN 'high' THEN r.rating >= 4 WHEN 'low' THEN r.rating <= 3 ELSE TRUE END
`

type CountProductReviewsParams struct {
	ProductID pgtype.Int8
	Filter    string
}

func (q *Queries) CountProductReviews(ctx context.Context, arg CountProductReviewsParams) (int64, error) {
	row := q.db.QueryRow(ctx, countProductReviews, arg.ProductID, arg.Filter)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const countReviewsAdmin = `-- name: CountReviewsAdmin :one
SELECT count(*) FROM product_reviews r
WHERE CASE $1::text WHEN 'unreplied' THEN r.reply = '' AND r.hidden_at IS NULL WHEN 'low' THEN r.rating <= 2 WHEN 'hidden' THEN r.hidden_at IS NOT NULL ELSE TRUE END
`

func (q *Queries) CountReviewsAdmin(ctx context.Context, filter string) (int64, error) {
	row := q.db.QueryRow(ctx, countReviewsAdmin, filter)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const getReviewAdmin = `-- name: GetReviewAdmin :one
SELECT r.id, r.order_item_id, r.product_id, r.author_name, r.rating, r.body, r.photo_urls, r.reply, r.hidden_at, r.created_at, r.updated_at, oi.order_id, oi.product_name, oi.size, oi.color, oi.image_url, o.customer_email
FROM product_reviews r JOIN order_items oi ON oi.id = r.order_item_id JOIN orders o ON o.id = oi.order_id
WHERE r.id = $1
`

type GetReviewAdminRow struct {
	ProductReview ProductReview
	OrderID       int64
	ProductName   string
	Size          string
	Color         string
	ImageUrl      string
	CustomerEmail string
}

func (q *Queries) GetReviewAdmin(ctx context.Context, id int64) (GetReviewAdminRow, error) {
	row := q.db.QueryRow(ctx, getReviewAdmin, id)
	var i GetReviewAdminRow
	err := row.Scan(
		&i.ProductReview.ID,
		&i.ProductReview.OrderItemID,
		&i.ProductReview.ProductID,
		&i.ProductReview.AuthorName,
		&i.ProductReview.Rating,
		&i.ProductReview.Body,
		&i.ProductReview.PhotoUrls,
		&i.ProductReview.Reply,
		&i.ProductReview.HiddenAt,
		&i.ProductReview.CreatedAt,
		&i.ProductReview.UpdatedAt,
		&i.OrderID,
		&i.ProductName,
		&i.Size,
		&i.Color,
		&i.ImageUrl,
		&i.CustomerEmail,
	)
	return i, err
}

const listOrderItemReviews = `-- name: ListOrderItemReviews :many
SELECT oi.id AS order_item_id, COALESCE(v.product_id, 0)::bigint AS product_id,
       COALESCE(r.rating, 0)::int AS rating, COALESCE(r.body, '')::text AS body,
       COALESCE(r.photo_urls, '{}')::text[] AS photo_urls, (r.hidden_at IS NOT NULL)::bool AS hidden
FROM order_items oi
LEFT JOIN product_variants v ON v.id = oi.variant_id
LEFT JOIN product_reviews r ON r.order_item_id = oi.id
WHERE oi.order_id = $1
ORDER BY oi.id
`

type ListOrderItemReviewsRow struct {
	OrderItemID int64
	ProductID   int64
	Rating      int32
	Body        string
	PhotoUrls   []string
	Hidden      bool
}

// Satu baris per barang pesanan. product_id 0 = produk atau variannya sudah dihapus; rating 0 = belum diulas.
func (q *Queries) ListOrderItemReviews(ctx context.Context, orderID int64) ([]ListOrderItemReviewsRow, error) {
	rows, err := q.db.Query(ctx, listOrderItemReviews, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListOrderItemReviewsRow{}
	for rows.Next() {
		var i ListOrderItemReviewsRow
		if err := rows.Scan(
			&i.OrderItemID,
			&i.ProductID,
			&i.Rating,
			&i.Body,
			&i.PhotoUrls,
			&i.Hidden,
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

const listProductReviews = `-- name: ListProductReviews :many
SELECT r.id, r.author_name, r.rating, r.body, r.photo_urls, r.reply, r.created_at, oi.size, oi.color
FROM product_reviews r JOIN order_items oi ON oi.id = r.order_item_id
WHERE r.product_id = $1 AND r.hidden_at IS NULL
  AND CASE $2::text WHEN 'photos' THEN cardinality(r.photo_urls) > 0 WHEN 'high' THEN r.rating >= 4 WHEN 'low' THEN r.rating <= 3 ELSE TRUE END
ORDER BY r.created_at DESC, r.id DESC LIMIT $4 OFFSET $3
`

type ListProductReviewsParams struct {
	ProductID pgtype.Int8
	Filter    string
	Off       int32
	Lim       int32
}

type ListProductReviewsRow struct {
	ID         int64
	AuthorName string
	Rating     int16
	Body       string
	PhotoUrls  []string
	Reply      string
	CreatedAt  pgtype.Timestamptz
	Size       string
	Color      string
}

// filter: ” = semua, photos = dengan foto, high = bintang 4 dan 5, low = bintang 1 sampai 3.
func (q *Queries) ListProductReviews(ctx context.Context, arg ListProductReviewsParams) ([]ListProductReviewsRow, error) {
	rows, err := q.db.Query(ctx, listProductReviews,
		arg.ProductID,
		arg.Filter,
		arg.Off,
		arg.Lim,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListProductReviewsRow{}
	for rows.Next() {
		var i ListProductReviewsRow
		if err := rows.Scan(
			&i.ID,
			&i.AuthorName,
			&i.Rating,
			&i.Body,
			&i.PhotoUrls,
			&i.Reply,
			&i.CreatedAt,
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

const listReviewsAdmin = `-- name: ListReviewsAdmin :many
SELECT r.id, r.author_name, r.rating, r.body, cardinality(r.photo_urls)::int AS photo_count,
       (r.reply <> '')::bool AS replied, (r.hidden_at IS NOT NULL)::bool AS hidden, r.created_at,
       oi.product_name, oi.size, oi.color, oi.image_url
FROM product_reviews r JOIN order_items oi ON oi.id = r.order_item_id
WHERE CASE $1::text WHEN 'unreplied' THEN r.reply = '' AND r.hidden_at IS NULL WHEN 'low' THEN r.rating <= 2 WHEN 'hidden' THEN r.hidden_at IS NOT NULL ELSE TRUE END
ORDER BY r.created_at DESC, r.id DESC LIMIT $3 OFFSET $2
`

type ListReviewsAdminParams struct {
	Filter string
	Off    int32
	Lim    int32
}

type ListReviewsAdminRow struct {
	ID          int64
	AuthorName  string
	Rating      int16
	Body        string
	PhotoCount  int32
	Replied     bool
	Hidden      bool
	CreatedAt   pgtype.Timestamptz
	ProductName string
	Size        string
	Color       string
	ImageUrl    string
}

// filter: ” = semua, unreplied = tampil dan belum dibalas, low = bintang 1 dan 2, hidden = disembunyikan.
func (q *Queries) ListReviewsAdmin(ctx context.Context, arg ListReviewsAdminParams) ([]ListReviewsAdminRow, error) {
	rows, err := q.db.Query(ctx, listReviewsAdmin, arg.Filter, arg.Off, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListReviewsAdminRow{}
	for rows.Next() {
		var i ListReviewsAdminRow
		if err := rows.Scan(
			&i.ID,
			&i.AuthorName,
			&i.Rating,
			&i.Body,
			&i.PhotoCount,
			&i.Replied,
			&i.Hidden,
			&i.CreatedAt,
			&i.ProductName,
			&i.Size,
			&i.Color,
			&i.ImageUrl,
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

const productExists = `-- name: ProductExists :one
SELECT EXISTS (SELECT 1 FROM products WHERE id = $1)
`

func (q *Queries) ProductExists(ctx context.Context, id int64) (bool, error) {
	row := q.db.QueryRow(ctx, productExists, id)
	var exists bool
	err := row.Scan(&exists)
	return exists, err
}

const productReviewPhotos = `-- name: ProductReviewPhotos :many
SELECT u.url::text AS url
FROM product_reviews r CROSS JOIN LATERAL unnest(r.photo_urls) WITH ORDINALITY AS u(url, n)
WHERE r.product_id = $1 AND r.hidden_at IS NULL
ORDER BY r.created_at DESC, r.id DESC, u.n LIMIT $2
`

type ProductReviewPhotosParams struct {
	ProductID pgtype.Int8
	Lim       int32
}

func (q *Queries) ProductReviewPhotos(ctx context.Context, arg ProductReviewPhotosParams) ([]string, error) {
	rows, err := q.db.Query(ctx, productReviewPhotos, arg.ProductID, arg.Lim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []string{}
	for rows.Next() {
		var url string
		if err := rows.Scan(&url); err != nil {
			return nil, err
		}
		items = append(items, url)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const productReviewStats = `-- name: ProductReviewStats :one
SELECT count(*) FILTER (WHERE rating = 1) AS stars1, count(*) FILTER (WHERE rating = 2) AS stars2,
       count(*) FILTER (WHERE rating = 3) AS stars3, count(*) FILTER (WHERE rating = 4) AS stars4,
       count(*) FILTER (WHERE rating = 5) AS stars5,
       COALESCE(SUM(cardinality(photo_urls)), 0)::bigint AS photo_count
FROM product_reviews WHERE product_id = $1 AND hidden_at IS NULL
`

type ProductReviewStatsRow struct {
	Stars1     int64
	Stars2     int64
	Stars3     int64
	Stars4     int64
	Stars5     int64
	PhotoCount int64
}

func (q *Queries) ProductReviewStats(ctx context.Context, productID pgtype.Int8) (ProductReviewStatsRow, error) {
	row := q.db.QueryRow(ctx, productReviewStats, productID)
	var i ProductReviewStatsRow
	err := row.Scan(
		&i.Stars1,
		&i.Stars2,
		&i.Stars3,
		&i.Stars4,
		&i.Stars5,
		&i.PhotoCount,
	)
	return i, err
}

const setReviewHidden = `-- name: SetReviewHidden :execrows
UPDATE product_reviews SET hidden_at = CASE WHEN $1::bool THEN COALESCE(hidden_at, now()) END WHERE id = $2
`

type SetReviewHiddenParams struct {
	Hidden bool
	ID     int64
}

func (q *Queries) SetReviewHidden(ctx context.Context, arg SetReviewHiddenParams) (int64, error) {
	result, err := q.db.Exec(ctx, setReviewHidden, arg.Hidden, arg.ID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const setReviewReply = `-- name: SetReviewReply :execrows
UPDATE product_reviews SET reply = $1 WHERE id = $2
`

type SetReviewReplyParams struct {
	Reply string
	ID    int64
}

func (q *Queries) SetReviewReply(ctx context.Context, arg SetReviewReplyParams) (int64, error) {
	result, err := q.db.Exec(ctx, setReviewReply, arg.Reply, arg.ID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const upsertReview = `-- name: UpsertReview :exec
INSERT INTO product_reviews (order_item_id, product_id, author_name, rating, body, photo_urls)
VALUES ($1, NULLIF($2::bigint, 0), $3, $4, $5, $6::text[])
ON CONFLICT (order_item_id) DO UPDATE
SET rating = EXCLUDED.rating, body = EXCLUDED.body, photo_urls = EXCLUDED.photo_urls, updated_at = now()
`

type UpsertReviewParams struct {
	OrderItemID int64
	ProductID   int64
	AuthorName  string
	Rating      int16
	Body        string
	PhotoUrls   []string
}

// Ulasan yang disembunyikan tetap tersembunyi setelah diubah; admin yang menampilkannya lagi.
func (q *Queries) UpsertReview(ctx context.Context, arg UpsertReviewParams) error {
	_, err := q.db.Exec(ctx, upsertReview,
		arg.OrderItemID,
		arg.ProductID,
		arg.AuthorName,
		arg.Rating,
		arg.Body,
		arg.PhotoUrls,
	)
	return err
}
