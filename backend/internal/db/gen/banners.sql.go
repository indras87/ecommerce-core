// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: banners.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const deleteBanner = `-- name: DeleteBanner :execrows
DELETE FROM banners WHERE id = $1
`

func (q *Queries) DeleteBanner(ctx context.Context, id int64) (int64, error) {
	result, err := q.db.Exec(ctx, deleteBanner, id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const insertBanner = `-- name: InsertBanner :one
INSERT INTO banners (slot, heading, label, title, body, image_url, image2_url, image_alt, button_label, link_url,
                     button2_label, link2_url, product_id, sort_order, is_active)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
        $11, $12, $13, $14, $15)
RETURNING id
`

type InsertBannerParams struct {
	Slot         string
	Heading      string
	Label        string
	Title        string
	Body         string
	ImageUrl     string
	Image2Url    string
	ImageAlt     string
	ButtonLabel  string
	LinkUrl      string
	Button2Label string
	Link2Url     string
	ProductID    pgtype.Int8
	SortOrder    int32
	IsActive     bool
}

func (q *Queries) InsertBanner(ctx context.Context, arg InsertBannerParams) (int64, error) {
	row := q.db.QueryRow(ctx, insertBanner,
		arg.Slot,
		arg.Heading,
		arg.Label,
		arg.Title,
		arg.Body,
		arg.ImageUrl,
		arg.Image2Url,
		arg.ImageAlt,
		arg.ButtonLabel,
		arg.LinkUrl,
		arg.Button2Label,
		arg.Link2Url,
		arg.ProductID,
		arg.SortOrder,
		arg.IsActive,
	)
	var id int64
	err := row.Scan(&id)
	return id, err
}

const listBanners = `-- name: ListBanners :many
SELECT b.id, b.slot, b.heading, b.label, b.title, b.body, b.image_url, b.image2_url, b.image_alt, b.button_label, b.link_url, b.button2_label, b.link2_url, b.product_id, b.sort_order, b.is_active, b.created_at, b.updated_at,
       COALESCE(p.name, '')::text AS product_name,
       COALESCE(p.images, '{}'::jsonb)::jsonb AS product_images,
       COALESCE((SELECT MIN(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, $1::timestamptz)) FROM product_variants v WHERE v.product_id = p.id), 0)::bigint AS min_price,
       COALESCE((SELECT MAX(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, $1::timestamptz)) FROM product_variants v WHERE v.product_id = p.id), 0)::bigint AS max_price
FROM banners b
LEFT JOIN products p ON p.id = b.product_id
WHERE (NOT $2::boolean OR b.is_active)
  AND ($3::bigint = 0 OR b.id = $3)
ORDER BY b.slot, b.sort_order, b.id
`

type ListBannersParams struct {
	At         pgtype.Timestamptz
	OnlyActive bool
	ID         int64
}

type ListBannersRow struct {
	Banner        Banner
	ProductName   string
	ProductImages []byte
	MinPrice      int64
	MaxPrice      int64
}

func (q *Queries) ListBanners(ctx context.Context, arg ListBannersParams) ([]ListBannersRow, error) {
	rows, err := q.db.Query(ctx, listBanners, arg.At, arg.OnlyActive, arg.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListBannersRow{}
	for rows.Next() {
		var i ListBannersRow
		if err := rows.Scan(
			&i.Banner.ID,
			&i.Banner.Slot,
			&i.Banner.Heading,
			&i.Banner.Label,
			&i.Banner.Title,
			&i.Banner.Body,
			&i.Banner.ImageUrl,
			&i.Banner.Image2Url,
			&i.Banner.ImageAlt,
			&i.Banner.ButtonLabel,
			&i.Banner.LinkUrl,
			&i.Banner.Button2Label,
			&i.Banner.Link2Url,
			&i.Banner.ProductID,
			&i.Banner.SortOrder,
			&i.Banner.IsActive,
			&i.Banner.CreatedAt,
			&i.Banner.UpdatedAt,
			&i.ProductName,
			&i.ProductImages,
			&i.MinPrice,
			&i.MaxPrice,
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

const updateBanner = `-- name: UpdateBanner :execrows
UPDATE banners
SET slot = $1, heading = $2, label = $3, title = $4, body = $5, image_url = $6,
    image2_url = $7, image_alt = $8, button_label = $9, link_url = $10,
    button2_label = $11, link2_url = $12, product_id = $13, sort_order = $14,
    is_active = $15, updated_at = now()
WHERE id = $16
`

type UpdateBannerParams struct {
	Slot         string
	Heading      string
	Label        string
	Title        string
	Body         string
	ImageUrl     string
	Image2Url    string
	ImageAlt     string
	ButtonLabel  string
	LinkUrl      string
	Button2Label string
	Link2Url     string
	ProductID    pgtype.Int8
	SortOrder    int32
	IsActive     bool
	ID           int64
}

func (q *Queries) UpdateBanner(ctx context.Context, arg UpdateBannerParams) (int64, error) {
	result, err := q.db.Exec(ctx, updateBanner,
		arg.Slot,
		arg.Heading,
		arg.Label,
		arg.Title,
		arg.Body,
		arg.ImageUrl,
		arg.Image2Url,
		arg.ImageAlt,
		arg.ButtonLabel,
		arg.LinkUrl,
		arg.Button2Label,
		arg.Link2Url,
		arg.ProductID,
		arg.SortOrder,
		arg.IsActive,
		arg.ID,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}
