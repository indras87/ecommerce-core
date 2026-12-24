-- name: ProductExists :one
SELECT EXISTS (SELECT 1 FROM products WHERE id = @id);

-- name: ListOrderItemReviews :many
-- Satu baris per barang pesanan. product_id 0 = produk atau variannya sudah dihapus; rating 0 = belum diulas.
SELECT oi.id AS order_item_id, COALESCE(v.product_id, 0)::bigint AS product_id,
       COALESCE(r.rating, 0)::int AS rating, COALESCE(r.body, '')::text AS body,
       COALESCE(r.photo_urls, '{}')::text[] AS photo_urls, (r.hidden_at IS NOT NULL)::bool AS hidden
FROM order_items oi
LEFT JOIN product_variants v ON v.id = oi.variant_id
LEFT JOIN product_reviews r ON r.order_item_id = oi.id
WHERE oi.order_id = @order_id
ORDER BY oi.id;

-- name: UpsertReview :exec
-- Ulasan yang disembunyikan tetap tersembunyi setelah diubah; admin yang menampilkannya lagi.
INSERT INTO product_reviews (order_item_id, product_id, author_name, rating, body, photo_urls)
VALUES (@order_item_id, NULLIF(@product_id::bigint, 0), @author_name, @rating, @body, @photo_urls::text[])
ON CONFLICT (order_item_id) DO UPDATE
SET rating = EXCLUDED.rating, body = EXCLUDED.body, photo_urls = EXCLUDED.photo_urls, updated_at = now();

-- name: ProductReviewStats :one
SELECT count(*) FILTER (WHERE rating = 1) AS stars1, count(*) FILTER (WHERE rating = 2) AS stars2,
       count(*) FILTER (WHERE rating = 3) AS stars3, count(*) FILTER (WHERE rating = 4) AS stars4,
       count(*) FILTER (WHERE rating = 5) AS stars5,
       COALESCE(SUM(cardinality(photo_urls)), 0)::bigint AS photo_count
FROM product_reviews WHERE product_id = @product_id AND hidden_at IS NULL;

-- name: ProductReviewPhotos :many
SELECT u.url::text AS url
FROM product_reviews r CROSS JOIN LATERAL unnest(r.photo_urls) WITH ORDINALITY AS u(url, n)
WHERE r.product_id = @product_id AND r.hidden_at IS NULL
ORDER BY r.created_at DESC, r.id DESC, u.n LIMIT @lim;

-- name: ListProductReviews :many
-- filter: '' = semua, photos = dengan foto, high = bintang 4 dan 5, low = bintang 1 sampai 3.
SELECT r.id, r.author_name, r.rating, r.body, r.photo_urls, r.reply, r.created_at, oi.size, oi.color
FROM product_reviews r JOIN order_items oi ON oi.id = r.order_item_id
WHERE r.product_id = @product_id AND r.hidden_at IS NULL
  AND CASE @filter::text WHEN 'photos' THEN cardinality(r.photo_urls) > 0 WHEN 'high' THEN r.rating >= 4 WHEN 'low' THEN r.rating <= 3 ELSE TRUE END
ORDER BY r.created_at DESC, r.id DESC LIMIT @lim OFFSET @off;

-- name: CountProductReviews :one
SELECT count(*) FROM product_reviews r
WHERE r.product_id = @product_id AND r.hidden_at IS NULL
  AND CASE @filter::text WHEN 'photos' THEN cardinality(r.photo_urls) > 0 WHEN 'high' THEN r.rating >= 4 WHEN 'low' THEN r.rating <= 3 ELSE TRUE END;

-- name: ListReviewsAdmin :many
-- filter: '' = semua, unreplied = tampil dan belum dibalas, low = bintang 1 dan 2, hidden = disembunyikan.
SELECT r.id, r.author_name, r.rating, r.body, cardinality(r.photo_urls)::int AS photo_count,
       (r.reply <> '')::bool AS replied, (r.hidden_at IS NOT NULL)::bool AS hidden, r.created_at,
       oi.product_name, oi.size, oi.color, oi.image_url
FROM product_reviews r JOIN order_items oi ON oi.id = r.order_item_id
WHERE CASE @filter::text WHEN 'unreplied' THEN r.reply = '' AND r.hidden_at IS NULL WHEN 'low' THEN r.rating <= 2 WHEN 'hidden' THEN r.hidden_at IS NOT NULL ELSE TRUE END
ORDER BY r.created_at DESC, r.id DESC LIMIT @lim OFFSET @off;

-- name: CountReviewsAdmin :one
SELECT count(*) FROM product_reviews r
WHERE CASE @filter::text WHEN 'unreplied' THEN r.reply = '' AND r.hidden_at IS NULL WHEN 'low' THEN r.rating <= 2 WHEN 'hidden' THEN r.hidden_at IS NOT NULL ELSE TRUE END;

-- name: GetReviewAdmin :one
SELECT sqlc.embed(r), oi.order_id, oi.product_name, oi.size, oi.color, oi.image_url, o.customer_email
FROM product_reviews r JOIN order_items oi ON oi.id = r.order_item_id JOIN orders o ON o.id = oi.order_id
WHERE r.id = @id;

-- name: SetReviewReply :execrows
UPDATE product_reviews SET reply = @reply WHERE id = @id;

-- name: SetReviewHidden :execrows
UPDATE product_reviews SET hidden_at = CASE WHEN @hidden::bool THEN COALESCE(hidden_at, now()) END WHERE id = @id;
