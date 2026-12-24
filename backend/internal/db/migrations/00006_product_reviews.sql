-- +goose Up
-- Ulasan pembeli: satu per barang pesanan, hanya untuk pesanan yang sudah diterima.
CREATE TABLE product_reviews (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  order_item_id BIGINT NOT NULL UNIQUE REFERENCES order_items(id) ON DELETE CASCADE,
  product_id    BIGINT REFERENCES products(id) ON DELETE SET NULL, -- NULL: produknya sudah dihapus
  author_name   TEXT NOT NULL,                                     -- sudah disingkat, misalnya "Rani P."
  rating        SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
  body          TEXT NOT NULL DEFAULT '' CHECK (char_length(body) <= 1000),
  photo_urls    TEXT[] NOT NULL DEFAULT '{}' CHECK (cardinality(photo_urls) <= 3),
  reply         TEXT NOT NULL DEFAULT '' CHECK (char_length(reply) <= 1000),
  hidden_at     TIMESTAMPTZ,                                       -- terisi: tidak tampil dan tidak dihitung
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()                 -- diubah pembeli
);
CREATE INDEX product_reviews_product_idx ON product_reviews (product_id, created_at DESC) WHERE hidden_at IS NULL;
CREATE INDEX product_reviews_created_idx ON product_reviews (created_at DESC);

-- +goose Down
DROP TABLE product_reviews;
