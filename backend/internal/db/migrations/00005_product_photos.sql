-- +goose Up
-- Galeri produk: ["https://...", ...], maksimal 10, urutan array = urutan tampil.
-- Foto utama per warna tetap di products.images karena dipakai keranjang dan pesanan.
ALTER TABLE products ADD COLUMN photos JSONB NOT NULL DEFAULT '[]'::jsonb
  CHECK (jsonb_typeof(photos) = 'array' AND jsonb_array_length(photos) <= 10);

-- +goose Down
ALTER TABLE products DROP COLUMN photos;
