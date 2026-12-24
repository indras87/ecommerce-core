-- +goose Up
-- Panduan ukuran per kategori: satu baris per ukuran, kolom dipisah tab atau titik koma.
ALTER TABLE categories ADD COLUMN size_guide TEXT NOT NULL DEFAULT '' CHECK (char_length(size_guide) <= 2000);

-- +goose Down
ALTER TABLE categories DROP COLUMN size_guide;
