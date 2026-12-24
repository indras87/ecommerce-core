-- +goose Up
-- Catatan perubahan yang berhasil dilakukan admin.
CREATE TABLE admin_audit (
  id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  admin_id    TEXT NOT NULL,
  admin_email TEXT NOT NULL,
  action      TEXT NOT NULL,             -- "PUT /api/admin/products/{id}"
  target      TEXT NOT NULL DEFAULT '',  -- nilai {id}; kosong saat membuat data baru
  payload     JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX admin_audit_created_idx ON admin_audit (created_at DESC);

-- +goose Down
DROP TABLE admin_audit;
