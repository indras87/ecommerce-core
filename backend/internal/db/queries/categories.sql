-- name: ListCategories :many
SELECT * FROM categories ORDER BY name;

-- name: GetCategoryBySlug :one
SELECT * FROM categories WHERE slug = @slug;

-- name: CreateCategory :one
INSERT INTO categories (name, slug, size_guide) VALUES (@name, @slug, @size_guide) RETURNING *;

-- name: UpdateCategory :one
UPDATE categories SET name = @name, slug = @slug, size_guide = COALESCE(sqlc.narg('size_guide')::text, size_guide)
WHERE id = @id RETURNING *;

-- name: DeleteCategory :execrows
DELETE FROM categories WHERE id = @id;
