// Code generated from SQL queries. DO NOT EDIT.
// versions:
//   sqlc v1.31.1
// source: products.sql

package gen

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

const countAdminProducts = `-- name: CountAdminProducts :one
SELECT COUNT(*)
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE ($1::text = '' OR c.slug = $1::text)
  AND ($2::text = '' OR p.name ILIKE '%' || $2::text || '%')
`

type CountAdminProductsParams struct {
	Category string
	Search   string
}

func (q *Queries) CountAdminProducts(ctx context.Context, arg CountAdminProductsParams) (int64, error) {
	row := q.db.QueryRow(ctx, countAdminProducts, arg.Category, arg.Search)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const countPublicProducts = `-- name: CountPublicProducts :one
SELECT COUNT(*)
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE ($1::text = '' OR c.slug = $1::text)
  AND ($2::text = '' OR p.name ILIKE '%' || $2::text || '%'
       OR p.short_description ILIKE '%' || $2::text || '%')
  AND ($3::text = '' OR EXISTS (SELECT 1 FROM wishlists w WHERE w.user_id = $3::text AND w.product_id = p.id))
  AND (NOT $4::boolean OR (p.sale_percent IS NOT NULL AND $5::timestamptz >= p.sale_starts_at AND $5::timestamptz < p.sale_ends_at))
  AND EXISTS (SELECT 1 FROM product_variants v WHERE v.product_id = p.id)
`

type CountPublicProductsParams struct {
	Category string
	Search   string
	SavedBy  string
	SaleOnly bool
	At       pgtype.Timestamptz
}

func (q *Queries) CountPublicProducts(ctx context.Context, arg CountPublicProductsParams) (int64, error) {
	row := q.db.QueryRow(ctx, countPublicProducts,
		arg.Category,
		arg.Search,
		arg.SavedBy,
		arg.SaleOnly,
		arg.At,
	)
	var count int64
	err := row.Scan(&count)
	return count, err
}

const deleteProduct = `-- name: DeleteProduct :execrows
DELETE FROM products WHERE id = $1
`

func (q *Queries) DeleteProduct(ctx context.Context, id int64) (int64, error) {
	result, err := q.db.Exec(ctx, deleteProduct, id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const deleteVariant = `-- name: DeleteVariant :execrows
DELETE FROM product_variants WHERE id = $1
`

func (q *Queries) DeleteVariant(ctx context.Context, id int64) (int64, error) {
	result, err := q.db.Exec(ctx, deleteVariant, id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

const getProduct = `-- name: GetProduct :one
SELECT p.id, p.name, p.slug, p.short_description, p.description, p.category_id, p.weight_grams, p.images, p.created_at, p.updated_at, p.photos, p.sale_percent, p.sale_starts_at, p.sale_ends_at, c.slug AS category_slug, c.size_guide
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE p.id = $1
`

type GetProductRow struct {
	ID               int64
	Name             string
	Slug             string
	ShortDescription string
	Description      string
	CategoryID       int64
	WeightGrams      int32
	Images           []byte
	CreatedAt        pgtype.Timestamptz
	UpdatedAt        pgtype.Timestamptz
	Photos           []byte
	SalePercent      pgtype.Int2
	SaleStartsAt     pgtype.Timestamptz
	SaleEndsAt       pgtype.Timestamptz
	CategorySlug     string
	SizeGuide        string
}

func (q *Queries) GetProduct(ctx context.Context, id int64) (GetProductRow, error) {
	row := q.db.QueryRow(ctx, getProduct, id)
	var i GetProductRow
	err := row.Scan(
		&i.ID,
		&i.Name,
		&i.Slug,
		&i.ShortDescription,
		&i.Description,
		&i.CategoryID,
		&i.WeightGrams,
		&i.Images,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.Photos,
		&i.SalePercent,
		&i.SaleStartsAt,
		&i.SaleEndsAt,
		&i.CategorySlug,
		&i.SizeGuide,
	)
	return i, err
}

const getVariantsByIDs = `-- name: GetVariantsByIDs :many
SELECT v.id, v.sku, v.size, v.color, sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, $1::timestamptz)::bigint AS price, v.stock, p.name AS product_name, p.images, p.weight_grams
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE v.id = ANY($2::bigint[])
`

type GetVariantsByIDsParams struct {
	At  pgtype.Timestamptz
	Ids []int64
}

type GetVariantsByIDsRow struct {
	ID          int64
	Sku         string
	Size        string
	Color       string
	Price       int64
	Stock       int32
	ProductName string
	Images      []byte
	WeightGrams int32
}

func (q *Queries) GetVariantsByIDs(ctx context.Context, arg GetVariantsByIDsParams) ([]GetVariantsByIDsRow, error) {
	rows, err := q.db.Query(ctx, getVariantsByIDs, arg.At, arg.Ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GetVariantsByIDsRow{}
	for rows.Next() {
		var i GetVariantsByIDsRow
		if err := rows.Scan(
			&i.ID,
			&i.Sku,
			&i.Size,
			&i.Color,
			&i.Price,
			&i.Stock,
			&i.ProductName,
			&i.Images,
			&i.WeightGrams,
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

const insertProduct = `-- name: InsertProduct :one
INSERT INTO products (name, slug, short_description, description, category_id, weight_grams, images, photos)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, name, slug, short_description, description, category_id, weight_grams, images, created_at, updated_at, photos, sale_percent, sale_starts_at, sale_ends_at
`

type InsertProductParams struct {
	Name             string
	Slug             string
	ShortDescription string
	Description      string
	CategoryID       int64
	WeightGrams      int32
	Images           []byte
	Photos           []byte
}

func (q *Queries) InsertProduct(ctx context.Context, arg InsertProductParams) (Product, error) {
	row := q.db.QueryRow(ctx, insertProduct,
		arg.Name,
		arg.Slug,
		arg.ShortDescription,
		arg.Description,
		arg.CategoryID,
		arg.WeightGrams,
		arg.Images,
		arg.Photos,
	)
	var i Product
	err := row.Scan(
		&i.ID,
		&i.Name,
		&i.Slug,
		&i.ShortDescription,
		&i.Description,
		&i.CategoryID,
		&i.WeightGrams,
		&i.Images,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.Photos,
		&i.SalePercent,
		&i.SaleStartsAt,
		&i.SaleEndsAt,
	)
	return i, err
}

const insertVariant = `-- name: InsertVariant :one
INSERT INTO product_variants (product_id, sku, size, color, price, stock)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, product_id, sku, size, color, price, stock, created_at, updated_at
`

type InsertVariantParams struct {
	ProductID int64
	Sku       string
	Size      string
	Color     string
	Price     int64
	Stock     int32
}

func (q *Queries) InsertVariant(ctx context.Context, arg InsertVariantParams) (ProductVariant, error) {
	row := q.db.QueryRow(ctx, insertVariant,
		arg.ProductID,
		arg.Sku,
		arg.Size,
		arg.Color,
		arg.Price,
		arg.Stock,
	)
	var i ProductVariant
	err := row.Scan(
		&i.ID,
		&i.ProductID,
		&i.Sku,
		&i.Size,
		&i.Color,
		&i.Price,
		&i.Stock,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}

const listAdminProducts = `-- name: ListAdminProducts :many
SELECT p.id, p.name, p.slug, c.slug AS category_slug,
       COALESCE(MIN(v.price), 0)::bigint AS min_price,
       COALESCE(MAX(v.price), 0)::bigint AS max_price,
       COUNT(v.id)::bigint AS variant_count,
       COALESCE(SUM(v.stock), 0)::bigint AS total_stock,
       COALESCE((SELECT value FROM jsonb_each_text(p.images) ORDER BY key LIMIT 1), '')::text AS image,
       p.created_at
FROM products p
JOIN categories c ON c.id = p.category_id
LEFT JOIN product_variants v ON v.product_id = p.id
WHERE ($1::text = '' OR c.slug = $1::text)
  AND ($2::text = '' OR p.name ILIKE '%' || $2::text || '%')
GROUP BY p.id, c.slug
ORDER BY p.created_at DESC, p.id DESC
LIMIT $4 OFFSET $3
`

type ListAdminProductsParams struct {
	Category string
	Search   string
	Off      int32
	Lim      int32
}

type ListAdminProductsRow struct {
	ID           int64
	Name         string
	Slug         string
	CategorySlug string
	MinPrice     int64
	MaxPrice     int64
	VariantCount int64
	TotalStock   int64
	Image        string
	CreatedAt    pgtype.Timestamptz
}

func (q *Queries) ListAdminProducts(ctx context.Context, arg ListAdminProductsParams) ([]ListAdminProductsRow, error) {
	rows, err := q.db.Query(ctx, listAdminProducts,
		arg.Category,
		arg.Search,
		arg.Off,
		arg.Lim,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListAdminProductsRow{}
	for rows.Next() {
		var i ListAdminProductsRow
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.Slug,
			&i.CategorySlug,
			&i.MinPrice,
			&i.MaxPrice,
			&i.VariantCount,
			&i.TotalStock,
			&i.Image,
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

const listPublicProducts = `-- name: ListPublicProducts :many
SELECT p.id, p.name, p.slug, p.short_description, c.slug AS category_slug, p.images, p.created_at,
       MIN(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, $1::timestamptz))::bigint AS min_price,
       MAX(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, $1::timestamptz))::bigint AS max_price,
       MIN(v.price)::bigint AS base_min_price,
       MAX(v.price)::bigint AS base_max_price,
       (CASE WHEN p.sale_percent IS NOT NULL AND $1::timestamptz >= p.sale_starts_at AND $1::timestamptz < p.sale_ends_at THEN p.sale_percent ELSE 0 END)::int AS sale_percent,
       p.sale_ends_at,
       COALESCE((SELECT round(avg(r.rating), 1) FROM product_reviews r WHERE r.product_id = p.id AND r.hidden_at IS NULL), 0)::float8 AS rating_average,
       (SELECT count(*) FROM product_reviews r WHERE r.product_id = p.id AND r.hidden_at IS NULL)::bigint AS rating_count
FROM products p
JOIN product_variants v ON v.product_id = p.id
JOIN categories c ON c.id = p.category_id
WHERE ($2::text = '' OR c.slug = $2::text)
  AND ($3::text = '' OR p.name ILIKE '%' || $3::text || '%'
       OR p.short_description ILIKE '%' || $3::text || '%')
  AND ($4::text = '' OR EXISTS (SELECT 1 FROM wishlists w WHERE w.user_id = $4::text AND w.product_id = p.id))
  AND (NOT $5::boolean OR (p.sale_percent IS NOT NULL AND $1::timestamptz >= p.sale_starts_at AND $1::timestamptz < p.sale_ends_at))
GROUP BY p.id, c.slug
ORDER BY (SELECT w.created_at FROM wishlists w WHERE w.user_id = $4::text AND w.product_id = p.id) DESC NULLS LAST,
         CASE WHEN $6::text = 'price_asc' THEN MIN(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, $1::timestamptz)) END ASC,
         CASE WHEN $6::text = 'price_desc' THEN MIN(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, $1::timestamptz)) END DESC,
         CASE WHEN $6::text = 'oldest' THEN p.created_at END ASC,
         p.created_at DESC, p.id DESC
LIMIT $8 OFFSET $7
`

type ListPublicProductsParams struct {
	At       pgtype.Timestamptz
	Category string
	Search   string
	SavedBy  string
	SaleOnly bool
	Sort     string
	Off      int32
	Lim      int32
}

type ListPublicProductsRow struct {
	ID               int64
	Name             string
	Slug             string
	ShortDescription string
	CategorySlug     string
	Images           []byte
	CreatedAt        pgtype.Timestamptz
	MinPrice         int64
	MaxPrice         int64
	BaseMinPrice     int64
	BaseMaxPrice     int64
	SalePercent      int32
	SaleEndsAt       pgtype.Timestamptz
	RatingAverage    float64
	RatingCount      int64
}

func (q *Queries) ListPublicProducts(ctx context.Context, arg ListPublicProductsParams) ([]ListPublicProductsRow, error) {
	rows, err := q.db.Query(ctx, listPublicProducts,
		arg.At,
		arg.Category,
		arg.Search,
		arg.SavedBy,
		arg.SaleOnly,
		arg.Sort,
		arg.Off,
		arg.Lim,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListPublicProductsRow{}
	for rows.Next() {
		var i ListPublicProductsRow
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.Slug,
			&i.ShortDescription,
			&i.CategorySlug,
			&i.Images,
			&i.CreatedAt,
			&i.MinPrice,
			&i.MaxPrice,
			&i.BaseMinPrice,
			&i.BaseMaxPrice,
			&i.SalePercent,
			&i.SaleEndsAt,
			&i.RatingAverage,
			&i.RatingCount,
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

const listPublicVariants = `-- name: ListPublicVariants :many
SELECT v.id, sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, $1::timestamptz)::bigint AS price, v.price AS base_price
FROM product_variants v JOIN products p ON p.id = v.product_id WHERE p.id = $2
`

type ListPublicVariantsParams struct {
	At        pgtype.Timestamptz
	ProductID int64
}

type ListPublicVariantsRow struct {
	ID        int64
	Price     int64
	BasePrice int64
}

// price sudah memperhitungkan promo yang aktif pada @at; base_price adalah harga dasar.
func (q *Queries) ListPublicVariants(ctx context.Context, arg ListPublicVariantsParams) ([]ListPublicVariantsRow, error) {
	rows, err := q.db.Query(ctx, listPublicVariants, arg.At, arg.ProductID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListPublicVariantsRow{}
	for rows.Next() {
		var i ListPublicVariantsRow
		if err := rows.Scan(&i.ID, &i.Price, &i.BasePrice); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const listVariantsByProduct = `-- name: ListVariantsByProduct :many
SELECT id, product_id, sku, size, color, price, stock, created_at, updated_at FROM product_variants WHERE product_id = $1 ORDER BY id
`

func (q *Queries) ListVariantsByProduct(ctx context.Context, productID int64) ([]ProductVariant, error) {
	rows, err := q.db.Query(ctx, listVariantsByProduct, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ProductVariant{}
	for rows.Next() {
		var i ProductVariant
		if err := rows.Scan(
			&i.ID,
			&i.ProductID,
			&i.Sku,
			&i.Size,
			&i.Color,
			&i.Price,
			&i.Stock,
			&i.CreatedAt,
			&i.UpdatedAt,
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

const lockProduct = `-- name: LockProduct :one
SELECT id, name, slug, short_description, description, category_id, weight_grams, images, created_at, updated_at, photos, sale_percent, sale_starts_at, sale_ends_at FROM products WHERE id = $1 FOR UPDATE
`

func (q *Queries) LockProduct(ctx context.Context, id int64) (Product, error) {
	row := q.db.QueryRow(ctx, lockProduct, id)
	var i Product
	err := row.Scan(
		&i.ID,
		&i.Name,
		&i.Slug,
		&i.ShortDescription,
		&i.Description,
		&i.CategoryID,
		&i.WeightGrams,
		&i.Images,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.Photos,
		&i.SalePercent,
		&i.SaleStartsAt,
		&i.SaleEndsAt,
	)
	return i, err
}

const productSlugExists = `-- name: ProductSlugExists :one
SELECT EXISTS (SELECT 1 FROM products WHERE slug = $1)
`

func (q *Queries) ProductSlugExists(ctx context.Context, slug string) (bool, error) {
	row := q.db.QueryRow(ctx, productSlugExists, slug)
	var exists bool
	err := row.Scan(&exists)
	return exists, err
}

const setProductSale = `-- name: SetProductSale :exec
UPDATE products SET sale_percent = $1, sale_starts_at = $2, sale_ends_at = $3, updated_at = now()
WHERE id = $4
`

type SetProductSaleParams struct {
	Percent  pgtype.Int2
	StartsAt pgtype.Timestamptz
	EndsAt   pgtype.Timestamptz
	ID       int64
}

func (q *Queries) SetProductSale(ctx context.Context, arg SetProductSaleParams) error {
	_, err := q.db.Exec(ctx, setProductSale,
		arg.Percent,
		arg.StartsAt,
		arg.EndsAt,
		arg.ID,
	)
	return err
}

const updateProduct = `-- name: UpdateProduct :one
UPDATE products
SET name = $1, short_description = $2, description = $3,
    category_id = $4, weight_grams = $5, images = $6,
    photos = COALESCE($7::jsonb, photos), updated_at = now()
WHERE id = $8
RETURNING id, name, slug, short_description, description, category_id, weight_grams, images, created_at, updated_at, photos, sale_percent, sale_starts_at, sale_ends_at
`

type UpdateProductParams struct {
	Name             string
	ShortDescription string
	Description      string
	CategoryID       int64
	WeightGrams      int32
	Images           []byte
	Photos           []byte
	ID               int64
}

func (q *Queries) UpdateProduct(ctx context.Context, arg UpdateProductParams) (Product, error) {
	row := q.db.QueryRow(ctx, updateProduct,
		arg.Name,
		arg.ShortDescription,
		arg.Description,
		arg.CategoryID,
		arg.WeightGrams,
		arg.Images,
		arg.Photos,
		arg.ID,
	)
	var i Product
	err := row.Scan(
		&i.ID,
		&i.Name,
		&i.Slug,
		&i.ShortDescription,
		&i.Description,
		&i.CategoryID,
		&i.WeightGrams,
		&i.Images,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.Photos,
		&i.SalePercent,
		&i.SaleStartsAt,
		&i.SaleEndsAt,
	)
	return i, err
}

const updateVariant = `-- name: UpdateVariant :one
UPDATE product_variants SET sku = $1, price = $2, updated_at = now()
WHERE id = $3
RETURNING id, product_id, sku, size, color, price, stock, created_at, updated_at
`

type UpdateVariantParams struct {
	Sku   string
	Price int64
	ID    int64
}

func (q *Queries) UpdateVariant(ctx context.Context, arg UpdateVariantParams) (ProductVariant, error) {
	row := q.db.QueryRow(ctx, updateVariant, arg.Sku, arg.Price, arg.ID)
	var i ProductVariant
	err := row.Scan(
		&i.ID,
		&i.ProductID,
		&i.Sku,
		&i.Size,
		&i.Color,
		&i.Price,
		&i.Stock,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}
