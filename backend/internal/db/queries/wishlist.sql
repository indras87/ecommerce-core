-- name: IsWishlisted :one
SELECT EXISTS (SELECT 1 FROM wishlists WHERE user_id = @user_id AND product_id = @product_id);

-- name: CountWishlist :one
SELECT count(*) FROM wishlists WHERE user_id = @user_id AND product_id <> @except_product_id;

-- name: AddWishlist :exec
INSERT INTO wishlists (user_id, product_id) VALUES (@user_id, @product_id) ON CONFLICT DO NOTHING;

-- name: RemoveWishlist :exec
DELETE FROM wishlists WHERE user_id = @user_id AND product_id = @product_id;
