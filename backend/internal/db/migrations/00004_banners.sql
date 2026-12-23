-- +goose Up
-- Paket seed yang sudah pernah dijalankan. Data contoh yang dihapus admin tidak dibuat ulang.
CREATE TABLE seed_runs (
  name   TEXT PRIMARY KEY,
  ran_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Isi banner store. Daftar slot dan kolom yang dipakai tiap slot ada di internal/banner.
CREATE TABLE banners (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  slot          TEXT NOT NULL,
  heading       TEXT NOT NULL DEFAULT '',
  label         TEXT NOT NULL DEFAULT '',
  title         TEXT NOT NULL DEFAULT '',
  body          TEXT NOT NULL DEFAULT '',
  image_url     TEXT NOT NULL DEFAULT '',
  image2_url    TEXT NOT NULL DEFAULT '',
  image_alt     TEXT NOT NULL DEFAULT '',
  button_label  TEXT NOT NULL DEFAULT '',
  link_url      TEXT NOT NULL DEFAULT '',
  button2_label TEXT NOT NULL DEFAULT '',
  link2_url     TEXT NOT NULL DEFAULT '',
  product_id    BIGINT REFERENCES products(id) ON DELETE SET NULL,
  sort_order    INTEGER NOT NULL DEFAULT 0,
  is_active     BOOLEAN NOT NULL DEFAULT true,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX banners_slot_idx ON banners (slot, sort_order, id);

-- +goose Down
DROP TABLE banners;
DROP TABLE seed_runs;
