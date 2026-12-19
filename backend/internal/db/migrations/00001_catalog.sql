-- +goose Up
CREATE TABLE categories (
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name       TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
  slug       TEXT NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE products (
  id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name              TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
  slug              TEXT NOT NULL UNIQUE,
  short_description TEXT NOT NULL CHECK (char_length(short_description) BETWEEN 1 AND 60),
  description       TEXT NOT NULL,
  category_id       BIGINT NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
  weight_grams      INTEGER NOT NULL CHECK (weight_grams > 0),
  images            JSONB NOT NULL DEFAULT '{}'::jsonb,   -- {"black":"https://..."}
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX products_category_idx ON products (category_id);
CREATE INDEX products_created_idx ON products (created_at DESC);

CREATE TABLE product_variants (
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  sku        TEXT NOT NULL UNIQUE,
  size       TEXT NOT NULL,
  color      TEXT NOT NULL,
  price      BIGINT NOT NULL CHECK (price > 0),
  stock      INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (product_id, size, color)
);
CREATE INDEX product_variants_product_idx ON product_variants (product_id);
CREATE INDEX product_variants_stock_idx ON product_variants (stock);

CREATE TABLE inventory_movements (
  id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  variant_id        BIGINT NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
  delta             INTEGER NOT NULL CHECK (delta <> 0),
  stock_after       INTEGER NOT NULL CHECK (stock_after >= 0),
  reason            TEXT NOT NULL CHECK (reason IN
                      ('initial','adjustment','order_reserved','order_released','refund_restock','return_restock')),
  order_id          BIGINT,            -- FK ditambahkan di 00002 (tabel orders belum ada)
  return_request_id BIGINT,            -- FK ditambahkan di 00003
  admin_user_id     TEXT,
  note              TEXT,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX inventory_movements_variant_idx ON inventory_movements (variant_id, created_at DESC);

-- +goose Down
DROP TABLE inventory_movements;
DROP TABLE product_variants;
DROP TABLE products;
DROP TABLE categories;
