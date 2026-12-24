-- +goose Up
CREATE TABLE wishlists (
  user_id    TEXT NOT NULL,
  product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, product_id)
);

-- +goose Down
DROP TABLE wishlists;
