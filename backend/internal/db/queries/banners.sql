-- name: ListBanners :many
SELECT sqlc.embed(b),
       COALESCE(p.name, '')::text AS product_name,
       COALESCE(p.images, '{}'::jsonb)::jsonb AS product_images,
       COALESCE((SELECT MIN(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, @at::timestamptz)) FROM product_variants v WHERE v.product_id = p.id), 0)::bigint AS min_price,
       COALESCE((SELECT MAX(sale_price(v.price, p.sale_percent, p.sale_starts_at, p.sale_ends_at, @at::timestamptz)) FROM product_variants v WHERE v.product_id = p.id), 0)::bigint AS max_price
FROM banners b
LEFT JOIN products p ON p.id = b.product_id
WHERE (NOT @only_active::boolean OR b.is_active)
  AND (@id::bigint = 0 OR b.id = @id)
ORDER BY b.slot, b.sort_order, b.id;

-- name: InsertBanner :one
INSERT INTO banners (slot, heading, label, title, body, image_url, image2_url, image_alt, button_label, link_url,
                     button2_label, link2_url, product_id, sort_order, is_active)
VALUES (@slot, @heading, @label, @title, @body, @image_url, @image2_url, @image_alt, @button_label, @link_url,
        @button2_label, @link2_url, @product_id, @sort_order, @is_active)
RETURNING id;

-- name: UpdateBanner :execrows
UPDATE banners
SET slot = @slot, heading = @heading, label = @label, title = @title, body = @body, image_url = @image_url,
    image2_url = @image2_url, image_alt = @image_alt, button_label = @button_label, link_url = @link_url,
    button2_label = @button2_label, link2_url = @link2_url, product_id = @product_id, sort_order = @sort_order,
    is_active = @is_active, updated_at = now()
WHERE id = @id;

-- name: DeleteBanner :execrows
DELETE FROM banners WHERE id = @id;
