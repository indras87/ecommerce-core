-- +goose Up
CREATE TABLE vouchers (
  id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  code           TEXT NOT NULL UNIQUE CHECK (code = upper(code) AND char_length(code) BETWEEN 3 AND 32),
  type           TEXT NOT NULL CHECK (type IN ('percentage','fixed','free_shipping')),
  value          BIGINT NOT NULL,
  max_discount   BIGINT CHECK (max_discount > 0),
  min_subtotal   BIGINT NOT NULL DEFAULT 0 CHECK (min_subtotal >= 0),
  starts_at      TIMESTAMPTZ NOT NULL,
  ends_at        TIMESTAMPTZ NOT NULL,
  usage_limit    INTEGER CHECK (usage_limit >= 1),
  per_user_limit INTEGER CHECK (per_user_limit >= 1),
  is_active      BOOLEAN NOT NULL DEFAULT TRUE,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (ends_at > starts_at),
  CHECK (
    (type = 'percentage'    AND value BETWEEN 1 AND 100) OR
    (type = 'fixed'         AND value > 0) OR
    (type = 'free_shipping' AND value = 0)
  ),
  CHECK (type <> 'fixed' OR max_discount IS NULL)
);

CREATE TABLE orders (
  id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id            TEXT NOT NULL,
  customer_email     TEXT NOT NULL,
  customer_name      TEXT NOT NULL DEFAULT '',
  status             TEXT NOT NULL CHECK (status IN
                       ('pending_payment','paid','shipped','delivered','cancelled','refunded')),
  recipient_name     TEXT NOT NULL,
  phone              TEXT NOT NULL,
  address            TEXT NOT NULL,
  district           TEXT NOT NULL,
  city               TEXT NOT NULL,
  province           TEXT NOT NULL,
  postal_code        TEXT NOT NULL CHECK (postal_code ~ '^[0-9]{5}$'),
  area_id            TEXT,
  shipping_courier   TEXT NOT NULL,
  shipping_service   TEXT NOT NULL,
  subtotal           BIGINT NOT NULL CHECK (subtotal > 0),
  item_discount      BIGINT NOT NULL DEFAULT 0 CHECK (item_discount >= 0),
  shipping_cost      BIGINT NOT NULL CHECK (shipping_cost >= 0),
  shipping_discount  BIGINT NOT NULL DEFAULT 0 CHECK (shipping_discount >= 0),
  total              BIGINT NOT NULL CHECK (total > 0),
  refunded_amount    BIGINT NOT NULL DEFAULT 0 CHECK (refunded_amount >= 0 AND refunded_amount <= total),
  voucher_code       TEXT,
  delivered_at       TIMESTAMPTZ,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (item_discount <= subtotal),
  CHECK (shipping_discount <= shipping_cost),
  CHECK (total = subtotal - item_discount + shipping_cost - shipping_discount)
);
CREATE INDEX orders_user_idx ON orders (user_id, created_at DESC);
CREATE INDEX orders_status_idx ON orders (status, created_at DESC);

CREATE TABLE order_items (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  order_id      BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  variant_id    BIGINT REFERENCES product_variants(id) ON DELETE SET NULL,
  product_name  TEXT NOT NULL,
  sku           TEXT NOT NULL,
  size          TEXT NOT NULL,
  color         TEXT NOT NULL,
  image_url     TEXT NOT NULL DEFAULT '',
  unit_price    BIGINT NOT NULL CHECK (unit_price > 0),   -- snapshot harga varian saat checkout
  quantity      INTEGER NOT NULL CHECK (quantity > 0),
  restocked_qty INTEGER NOT NULL DEFAULT 0 CHECK (restocked_qty >= 0 AND restocked_qty <= quantity)
);
CREATE INDEX order_items_order_idx ON order_items (order_id);

ALTER TABLE inventory_movements
  ADD CONSTRAINT inventory_movements_order_fk FOREIGN KEY (order_id) REFERENCES orders(id);

CREATE TABLE voucher_redemptions (
  id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  voucher_id      BIGINT NOT NULL REFERENCES vouchers(id) ON DELETE RESTRICT,
  order_id        BIGINT NOT NULL UNIQUE REFERENCES orders(id) ON DELETE CASCADE,
  user_id         TEXT NOT NULL,
  discount_amount BIGINT NOT NULL CHECK (discount_amount >= 0),
  released_at     TIMESTAMPTZ,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX voucher_redemptions_voucher_idx ON voucher_redemptions (voucher_id) WHERE released_at IS NULL;
CREATE INDEX voucher_redemptions_user_idx ON voucher_redemptions (voucher_id, user_id) WHERE released_at IS NULL;

CREATE TABLE payments (
  id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  order_id           BIGINT NOT NULL UNIQUE REFERENCES orders(id) ON DELETE CASCADE,
  provider           TEXT NOT NULL,
  reference          TEXT NOT NULL,                  -- referensi kita, "PAY-<hex>"
  provider_reference TEXT,
  status             TEXT NOT NULL CHECK (status IN
                       ('pending','paid','failed','expired','partially_refunded','refunded')),
  amount             BIGINT NOT NULL CHECK (amount > 0),
  redirect_url       TEXT,
  expires_at         TIMESTAMPTZ NOT NULL,
  paid_at            TIMESTAMPTZ,
  raw_payload        JSONB,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (provider, reference)
);
CREATE INDEX payments_expiry_idx ON payments (expires_at) WHERE status = 'pending';

CREATE TABLE shipments (
  id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  order_id           BIGINT NOT NULL UNIQUE REFERENCES orders(id) ON DELETE CASCADE,
  provider           TEXT NOT NULL,
  courier            TEXT NOT NULL,
  service            TEXT NOT NULL,
  cost               BIGINT NOT NULL CHECK (cost >= 0),
  tracking_number    TEXT NOT NULL,
  provider_reference TEXT,
  status             TEXT NOT NULL CHECK (status IN ('pending','shipped','in_transit','delivered','failed')),
  created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (provider, tracking_number)
);

CREATE TABLE order_events (
  id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  order_id   BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  event_type TEXT NOT NULL,
  data       JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX order_events_order_idx ON order_events (order_id, created_at, id);

CREATE TABLE webhook_events (       -- idempotensi webhook Clerk (Svix id)
  provider     TEXT NOT NULL,
  event_id     TEXT NOT NULL,
  processed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (provider, event_id)
);

-- +goose Down
DROP TABLE webhook_events;
DROP TABLE order_events;
DROP TABLE shipments;
DROP TABLE payments;
DROP TABLE voucher_redemptions;
ALTER TABLE inventory_movements DROP CONSTRAINT inventory_movements_order_fk;
DROP TABLE order_items;
DROP TABLE orders;
DROP TABLE vouchers;
