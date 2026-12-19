-- +goose Up
CREATE TABLE return_requests (
  id                     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  order_id               BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  user_id                TEXT NOT NULL,
  status                 TEXT NOT NULL CHECK (status IN
                           ('requested','approved','shipped_back','received','refunded','rejected','cancelled')),
  reason                 TEXT NOT NULL CHECK (reason IN
                           ('damaged','wrong_item','not_as_described','size_issue','other')),
  description            TEXT NOT NULL CHECK (char_length(description) BETWEEN 10 AND 1000),
  photo_urls             TEXT[] NOT NULL DEFAULT '{}' CHECK (cardinality(photo_urls) <= 3),
  admin_note             TEXT,
  return_courier         TEXT,
  return_tracking_number TEXT,
  requested_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
  approved_at            TIMESTAMPTZ,
  rejected_at            TIMESTAMPTZ,
  shipped_back_at        TIMESTAMPTZ,
  received_at            TIMESTAMPTZ,
  refunded_at            TIMESTAMPTZ,
  cancelled_at           TIMESTAMPTZ,
  updated_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX return_requests_user_idx ON return_requests (user_id, requested_at DESC);
CREATE INDEX return_requests_status_idx ON return_requests (status, requested_at DESC);
CREATE UNIQUE INDEX return_requests_one_active_per_order
  ON return_requests (order_id) WHERE status IN ('requested','approved','shipped_back','received');

CREATE TABLE return_request_items (
  id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  return_request_id BIGINT NOT NULL REFERENCES return_requests(id) ON DELETE CASCADE,
  order_item_id     BIGINT NOT NULL REFERENCES order_items(id) ON DELETE CASCADE,
  quantity          INTEGER NOT NULL CHECK (quantity > 0),
  restock           BOOLEAN NOT NULL DEFAULT FALSE,   -- diputuskan admin saat barang diterima
  UNIQUE (return_request_id, order_item_id)
);

ALTER TABLE inventory_movements
  ADD CONSTRAINT inventory_movements_return_fk FOREIGN KEY (return_request_id) REFERENCES return_requests(id);

CREATE TABLE refunds (
  id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  order_id           BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  payment_id         BIGINT NOT NULL REFERENCES payments(id),
  return_request_id  BIGINT REFERENCES return_requests(id),
  amount             BIGINT NOT NULL CHECK (amount > 0),
  reason             TEXT NOT NULL CHECK (char_length(reason) BETWEEN 3 AND 500),
  status             TEXT NOT NULL CHECK (status IN ('pending','succeeded','failed')),
  provider_reference TEXT,
  admin_user_id      TEXT NOT NULL,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refunds_order_idx ON refunds (order_id);
CREATE INDEX refunds_provider_ref_idx ON refunds (provider_reference);

CREATE TABLE refund_items (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  refund_id     BIGINT NOT NULL REFERENCES refunds(id) ON DELETE CASCADE,
  order_item_id BIGINT NOT NULL REFERENCES order_items(id) ON DELETE CASCADE,
  quantity      INTEGER NOT NULL CHECK (quantity > 0),
  UNIQUE (refund_id, order_item_id)
);

-- +goose Down
DROP TABLE refund_items;
DROP TABLE refunds;
ALTER TABLE inventory_movements DROP CONSTRAINT inventory_movements_return_fk;
DROP TABLE return_request_items;
DROP TABLE return_requests;
