-- +goose Up
-- Promo persen per produk dengan rentang waktu [mulai, selesai).
ALTER TABLE products
  ADD COLUMN sale_percent   SMALLINT CHECK (sale_percent BETWEEN 1 AND 90),
  ADD COLUMN sale_starts_at TIMESTAMPTZ,
  ADD COLUMN sale_ends_at   TIMESTAMPTZ,
  ADD CONSTRAINT products_sale_check CHECK (
    (sale_percent IS NULL AND sale_starts_at IS NULL AND sale_ends_at IS NULL) OR
    (sale_percent IS NOT NULL AND sale_starts_at IS NOT NULL AND sale_ends_at IS NOT NULL AND sale_ends_at > sale_starts_at));

-- Satu-satunya rumus harga promo: dibulatkan ke bawah ke Rp100.
-- +goose StatementBegin
CREATE FUNCTION sale_price(price BIGINT, percent SMALLINT, starts TIMESTAMPTZ, ends TIMESTAMPTZ, at TIMESTAMPTZ)
RETURNS BIGINT LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE WHEN percent IS NOT NULL AND at >= starts AND at < ends
    THEN GREATEST(price * (100 - percent) / 10000 * 100, 1) ELSE price END;
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION sale_price;
ALTER TABLE products DROP CONSTRAINT products_sale_check, DROP COLUMN sale_percent, DROP COLUMN sale_starts_at, DROP COLUMN sale_ends_at;
