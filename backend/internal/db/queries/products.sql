-- name: InsertProduct :one
INSERT INTO products (name, slug, short_description, description, category_id, weight_grams, images, photos)
VALUES (@name, @slug, @short_description, @description, @category_id, @weight_grams, @images, @photos)
RETURNING *;

-- name: InsertVariant :one
INSERT INTO product_variants (product_id, sku, size, color, price, stock)
VALUES (@product_id, @sku, @size, @color, @price, @stock)
RETURNING *;

-- name: ProductSlugExists :one
SELECT EXISTS (SELECT 1 FROM products WHERE slug = @slug);

-- name: GetProduct :one
SELECT p.*, c.slug AS category_slug, c.size_guide
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE p.id = @id;

-- name: ListVariantsByProduct :many
SELECT * FROM product_variants WHERE product_id = @product_id ORDER BY id;

-- name: ListAdminProducts :many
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
WHERE (@category::text = '' OR c.slug = @category::text)
  AND (@search::text = '' OR p.name ILIKE '%' || @search::text || '%')
GROUP BY p.id, c.slug
ORDER BY p.created_at DESC, p.id DESC
LIMIT @lim OFFSET @off;

-- name: CountAdminProducts :one
SELECT COUNT(*)
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE (@category::text = '' OR c.slug = @category::text)
  AND (@search::text = '' OR p.name ILIKE '%' || @search::text || '%');

-- name: LockProduct :one
SELECT * FROM products WHERE id = @id FOR UPDATE;

-- name: UpdateProduct :one
UPDATE products
SET name = @name, short_description = @short_description, description = @description,
    category_id = @category_id, weight_grams = @weight_grams, images = @images,
    photos = COALESCE(sqlc.narg('photos')::jsonb, photos), updated_at = now()
WHERE id = @id
RETURNING *;

-- name: DeleteProduct :execrows
DELETE FROM products WHERE id = @id;

-- name: UpdateVariant :one
UPDATE product_variants SET sku = @sku, price = @price, updated_at = now()
WHERE id = @id
RETURNING *;

-- name: DeleteVariant :execrows
DELETE FROM product_variants WHERE id = @id;

-- name: ListPublicProducts :many
SELECT p.id, p.name, p.slug, p.short_description, c.slug AS category_slug, p.images, p.created_at,
       MIN(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, @at::timestamptz))::bigint AS min_price,
       MAX(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, @at::timestamptz))::bigint AS max_price,
       MIN(v.price)::bigint AS base_min_price,
       MAX(v.price)::bigint AS base_max_price,
       (CASE WHEN p.sale_percent IS NOT NULL AND @at::timestamptz >= p.sale_starts_at AND @at::timestamptz < p.sale_ends_at THEN p.sale_percent ELSE 0 END)::int AS sale_percent,
       p.sale_ends_at,
       COALESCE((SELECT round(avg(r.rating), 1) FROM product_reviews r WHERE r.product_id = p.id AND r.hidden_at IS NULL), 0)::float8 AS rating_average,
       (SELECT count(*) FROM product_reviews r WHERE r.product_id = p.id AND r.hidden_at IS NULL)::bigint AS rating_count
FROM products p
JOIN product_variants v ON v.product_id = p.id
JOIN categories c ON c.id = p.category_id
WHERE (@category::text = '' OR c.slug = @category::text)
  AND (@search::text = '' OR p.name ILIKE '%' || @search::text || '%'
       OR p.short_description ILIKE '%' || @search::text || '%')
  AND (@saved_by::text = '' OR EXISTS (SELECT 1 FROM wishlists w WHERE w.user_id = @saved_by::text AND w.product_id = p.id))
  AND (NOT @sale_only::boolean OR (p.sale_percent IS NOT NULL AND @at::timestamptz >= p.sale_starts_at AND @at::timestamptz < p.sale_ends_at))
GROUP BY p.id, c.slug
ORDER BY (SELECT w.created_at FROM wishlists w WHERE w.user_id = @saved_by::text AND w.product_id = p.id) DESC NULLS LAST,
         CASE WHEN @sort::text = 'price_asc' THEN MIN(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, @at::timestamptz)) END ASC,
         CASE WHEN @sort::text = 'price_desc' THEN MIN(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, @at::timestamptz)) END DESC,
         CASE WHEN @sort::text = 'oldest' THEN p.created_at END ASC,
         p.created_at DESC, p.id DESC
LIMIT @lim OFFSET @off;

-- name: CountPublicProducts :one
SELECT COUNT(*)
FROM products p
JOIN categories c ON c.id = p.category_id
WHERE (@category::text = '' OR c.slug = @category::text)
  AND (@search::text = '' OR p.name ILIKE '%' || @search::text || '%'
       OR p.short_description ILIKE '%' || @search::text || '%')
  AND (@saved_by::text = '' OR EXISTS (SELECT 1 FROM wishlists w WHERE w.user_id = @saved_by::text AND w.product_id = p.id))
  AND (NOT @sale_only::boolean OR (p.sale_percent IS NOT NULL AND @at::timestamptz >= p.sale_starts_at AND @at::timestamptz < p.sale_ends_at))
  AND EXISTS (SELECT 1 FROM product_variants v WHERE v.product_id = p.id);

-- name: GetVariantsByIDs :many
SELECT v.id, v.sku, v.size, v.color, sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, @at::timestamptz)::bigint AS price, v.stock, p.name AS product_name, p.images, p.weight_grams
FROM product_variants v
JOIN products p ON p.id = v.product_id
WHERE v.id = ANY(@ids::bigint[]);

-- name: ListPublicVariants :many
-- price sudah memperhitungkan promo yang aktif pada @at; base_price adalah harga dasar.
SELECT v.id, sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, @at::timestamptz)::bigint AS price, v.price AS base_price
FROM product_variants v JOIN products p ON p.id = v.product_id WHERE p.id = @product_id;

-- name: SetProductSale :exec
UPDATE products SET sale_percent = sqlc.narg('percent'), sale_starts_at = sqlc.narg('starts_at'), sale_ends_at = sqlc.narg('ends_at'), updated_at = now()
WHERE id = @id;
