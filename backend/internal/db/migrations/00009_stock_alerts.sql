-- +goose Up
-- Pembeli yang minta dikabari saat varian habis tersedia lagi. Satu yang menunggu per varian per pembeli.
CREATE TABLE stock_alerts (
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  variant_id BIGINT NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
  user_id    TEXT NOT NULL,
  email      TEXT NOT NULL,
  name       TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  sent_at    TIMESTAMPTZ
);
CREATE UNIQUE INDEX stock_alerts_waiting_idx ON stock_alerts (variant_id, user_id) WHERE sent_at IS NULL;

-- +goose Down
DROP TABLE stock_alerts;
