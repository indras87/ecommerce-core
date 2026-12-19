-- name: ListCategories :many
SELECT * FROM categories ORDER BY name;

-- name: GetCategoryBySlug :one
SELECT * FROM categories WHERE slug = @slug;

-- name: CreateCategory :one
INSERT INTO categories (name, slug) VALUES (@name, @slug) RETURNING *;

-- name: UpdateCategory :one
UPDATE categories SET name = @name, slug = @slug WHERE id = @id RETURNING *;

-- name: DeleteCategory :execrows
DELETE FROM categories WHERE id = @id;
