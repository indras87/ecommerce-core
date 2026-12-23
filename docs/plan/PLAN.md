# Rencana Implementasi `ecommerce-core`

Dokumen ini adalah sumber kebenaran untuk membangun `ecommerce-core`. Setiap langkah punya file task sendiri di `docs/plan/tasks/`. Kerjakan task sesuai urutan checklist di bagian 14. Jika dokumen ini diam tentang sesuatu, pilih opsi paling sederhana yang benar dan catat di bagian `## Log Deviasi`.

## 1. Tujuan dan batasan

**Tujuan.** Membangun `ecommerce-core`: engine e-commerce monolith yang headless (API-first) untuk pasar Indonesia, dengan storefront dan dashboard admin sebagai referensi. Engine ini akan menjadi inti beberapa toko di masa depan. Mulai dari database kosong; tidak ada migrasi data dari proyek lama.

**Lingkup masuk**
- Backend Go (satu binary HTTP) dengan satu PostgreSQL.
- Katalog: kategori, produk, varian ukuran × warna dengan harga dan stok sendiri.
- Stok dengan buku besar `inventory_movements` dan penyesuaian manual admin.
- Voucher (persen, nominal, gratis ongkir) dengan kuota total dan per user.
- Checkout dengan harga, stok, voucher, ongkir dan total dihitung di server.
- Pembayaran dan pengiriman lewat interface dengan provider `dummy`.
- Refund (sebagian/penuh, restock opsional) dan retur oleh pelanggan.
- Email lewat SMTP (Mailpit lokal), webhook Clerk, auth Clerk.
- `web/store` (storefront), `web/admin` (dashboard), `web/shared` (tipe, `apiFetch`, `formatRupiah`).

**Di luar lingkup**
- Adapter Midtrans, Xendit, Biteship, RajaOngkir (hanya panduan di bagian 9).
- Label pengiriman retur otomatis lewat provider logistik.
- Multi-gudang, multi-mata-uang, multi-toko.
- Fitur demo statis admin lama (TodoList, chart dummy).
- Test e2e browser.
- Penanganan otomatis pembayaran yang masuk setelah order dibatalkan (dicatat sebagai event dan log error; admin menanganinya manual).

**Acuan (hanya dibaca):** `../microservices-ecommerce`. Aturan validasi diambil dari `packages/types/src/*.ts` proyek itu (dirangkum di bagian 4).

## 2. Keputusan

### 2.1 Keputusan terkunci

| Topik | Keputusan | Alasan |
|---|---|---|
| Arsitektur | Monolith, satu PostgreSQL, tanpa Kafka dan MongoDB | Lebih sederhana dioperasikan dan dites |
| Provider | `PAYMENT_PROVIDER=dummy`, `SHIPPING_PROVIDER=dummy`, dipilih hanya di `cmd/api/main.go` | Domain tidak boleh tahu provider |
| Uang | IDR, `BIGINT` rupiah penuh, berat dalam gram | Tanpa pembulatan sen |
| Server menghitung | Harga, stok, voucher, ongkir, total selalu dihitung ulang | Client tidak dipercaya |
| Transaksi | Operasi uang/stok dalam satu transaksi, `UPDATE ... WHERE stock >= $n`, `SELECT ... FOR UPDATE` | Aman untuk request bersamaan |
| Backend | Go stabil terbaru, chi v5, `log/slog`, `os.Getenv`, pgx v5, sqlc, goose, directive `tool` | Sedikit dependensi, type-safe |
| Auth | Clerk Go SDK v2, role dari custom session claim `metadata.role == "admin"` | Sama dengan proyek lama |
| Webhook | Clerk lewat Svix; dummy lewat HMAC-SHA256; semua idempotent | Aman dan bisa diulang |
| Email | SMTP `net/smtp` di balik interface `Mailer`; Mailpit lokal | Tanpa vendor |
| Test | `go test` ke PostgreSQL asli (database test terpisah); Clerk, mailer, payment, shipping diganti fake | Perilaku SQL ikut teruji |
| Stok | Dipotong langsung saat checkout; dikembalikan tepat sekali saat cancel, refund+restock, retur+restock | Mencegah oversell |
| Voucher | Satu per order; kuota dihitung dari redemption yang belum dilepas; tidak dikembalikan saat refund | Sesuai ketentuan |
| Refund | Dieksekusi admin; dua transaksi dengan baris `pending` di antaranya | Tahan kegagalan jaringan |
| Retur | Pelanggan ajukan dalam `RETURN_WINDOW_DAYS` (7) sejak `delivered_at`; satu aktif per order | Sesuai ketentuan |
| Frontend | Astro `output: server` + `@astrojs/node` + Svelte 5 runes + Tailwind 4 + `@clerk/astro` + nanostores + chart.js | Sesuai ketentuan |
| Bahasa UI | Bahasa Indonesia | Pasar Indonesia |

### 2.2 Keputusan kecil tambahan

| # | Keputusan | Alasan |
|---|---|---|
| D1 | Primary key `BIGINT GENERATED ALWAYS AS IDENTITY`, di JSON berupa angka | Paling sederhana; tidak perlu paket UUID |
| D2 | Pengguna disimpan sebagai `user_id TEXT` (id Clerk); tidak ada tabel `users` | Clerk sumber kebenaran pengguna |
| D3 | Nama dan email pelanggan di-snapshot ke `orders` dari claim sesi `email` dan `name` | Email transaksi tidak butuh panggilan Clerk |
| D4 | Satu `payments` per order (`UNIQUE(order_id)`); `reference` kita (`PAY-<hex>`) dipakai provider sebagai order_id | Cocok dengan Midtrans `order_id` dan Xendit `external_id` |
| D5 | Baris `payments` dibuat `pending` di transaksi checkout, URL redirect diisi setelah provider menjawab | Job kedaluwarsa tetap menemukan order jika provider gagal di tengah |
| D6 | Order `cancelled` hanya dari `pending_payment`; "Batalkan & refund" menghasilkan `refunded` | Menjaga arti status |
| D7 | Email dikirim setelah commit, best-effort (gagal hanya di-log) | Email tidak boleh menggagalkan uang atau stok |
| D8 | Tabel `webhook_events(provider, event_id)` untuk idempotensi webhook Clerk | Svix mengirim ulang event |
| D9 | `order_items.restocked_qty` melacak jumlah yang sudah di-restock (refund atau retur) dengan check `<= quantity` | Restock tepat sekali |
| D10 | Kontrak provider refund: `error` berarti pasti tidak diterima (→ `failed`); hasil tidak pasti dikembalikan sebagai `pending` | Tidak ada refund ganda atau hilang |
| D11 | Slug produk dibuat server dari nama (tambah `-2`, `-3` bila bentrok) | Admin tidak perlu mengisi slug |
| D12 | Gambar produk disimpan di `products.images` JSONB `{warna: url}`, satu per warna. Galeri tambahan di `products.photos` (array URL, maksimal 10, urut tampil) | Sama dengan proyek lama |
| D13 | Stok hanya berubah lewat `inventory.Apply` (checkout, cancel, refund, retur, adjust); `PUT` varian tidak menerima stok | Satu jalur, selalu tercatat |
| D14 | Go test dijalankan `go test -p 1 ./...` | Semua package berbagi satu database test |
| D15 | Pelanggan mendapat 404 (bukan 403) untuk order/retur milik orang lain | Tidak membocorkan keberadaan |
| D16 | Dummy payment: `POST /dummy/payments/{ref}/notify` menandatangani lalu mengirim HTTP POST ke webhook backend sendiri | Meniru alur provider sungguhan |
| D17 | Penjaga admin: helper `guardAdmin` di setiap halaman + pengecekan middleware polos; skrip `check-guards` memastikan tidak ada halaman terlewat | `createRouteMatcher` sudah dihapus di `@clerk/astro` v4 |
| D18 | Pratinjau voucher menerima `shippingCost` dari client hanya untuk tampilan; checkout menghitung ulang dari provider | Pratinjau tanpa panggilan provider |
| D19 | Kode error voucher dikembalikan dengan HTTP 422 | Input valid secara bentuk tetapi ditolak aturan |
| D20 | `successful` di grafik = order berstatus `paid`, `shipped`, `delivered`, `refunded` | Menghitung semua order yang pernah dibayar |
| D21 | Webhook Biteship tidak memakai HMAC; header kunci/rahasia kustom (lihat bagian 9) | Sesuai dokumentasi Biteship |

## 3. Struktur folder final

```
ecommerce-core/
├── docker-compose.yml            postgres 17 + mailpit
├── docker/initdb/01-test-db.sql  membuat database ecommerce_test
├── Makefile                      up down migrate seed sqlc dev-* test lint check check-deps check-guards
├── README.md  .gitignore
├── docs/
│   ├── INTEGRATIONS.md           panduan adapter provider nyata (salinan bagian 9)
│   └── plan/                     dokumen ini dan tasks/
├── backend/
│   ├── go.mod  go.sum  sqlc.yaml .env.example
│   ├── scripts/check-deps.sh     domain tidak boleh mengimpor package dummy
│   ├── cmd/
│   │   ├── api/main.go           SATU-SATUNYA tempat wiring: config, pool, provider, router, job, shutdown; subcommand migrate
│   │   └── seed/main.go          data contoh (idempotent)
│   └── internal/
│       ├── config/               Load() dari env
│       ├── db/
│       │   ├── migrations/       00001_catalog.sql 00002_commerce.sql 00003_refund_return.sql (embed)
│       │   ├── queries/          file .sql untuk sqlc, satu per domain
│       │   ├── gen/              kode hasil sqlc (di-commit)
│       │   ├── pool.go tx.go migrate.go embed.go   pgxpool, WithTx, goose
│       ├── testutil/             NewDB, factory data test
│       ├── auth/                 Principal, Verifier (Clerk + Fake), Directory (Clerk + Fake)
│       ├── mail/                 Mailer, SMTP, Fake, templates
│       ├── catalog/              kategori, produk, varian (aturan dan service)
│       ├── inventory/            Apply/ApplyAll/Adjust: satu-satunya jalur ubah stok
│       ├── voucher/              Validate, Compute, Claim/Record/Release
│       ├── order/                status, totals, events, checkout, cancel, payment_apply, shipping_apply, shipment, view
│       ├── refund/               Create, Finalize
│       ├── returns/              Submit, customer, review, receive, refund, suggest
│       ├── payment/              interface Provider + Fake
│       │   └── dummy/            provider dummy + halaman bayar (HANYA diimpor cmd/api)
│       ├── shipping/             interface Provider, Address + Fake
│       │   └── dummy/            provider dummy (HANYA diimpor cmd/api)
│       ├── jobs/                 job pembatalan order kedaluwarsa
│       └── httpapi/              router, respond, pagination, auth_mw, satu file handler per domain
└── web/                          pnpm workspace
    ├── package.json  pnpm-workspace.yaml
    ├── shared/                   @core/shared: types, api (apiFetch, ApiError), money, cloudinary
    ├── store/                    Astro storefront (port 4321)
    │   └── src/{pages,components,layouts,stores,lib,styles}
    └── admin/                    Astro dashboard (port 4322)
        ├── scripts/check-guards.sh
        └── src/{pages,components,layouts,lib}
```

Satu file handler per domain di `httpapi`: `categories.go`, `products_admin.go`, `products_public.go`, `cart.go`, `inventory_admin.go`, `vouchers.go`, `vouchers_admin.go`, `shipping.go`, `checkout.go`, `orders_user.go`, `orders_admin.go`, `shipments_admin.go`, `stats_admin.go`, `refunds_admin.go`, `returns_user.go`, `returns_admin.go`, `users_admin.go`, `webhooks_payment.go`, `webhooks_shipping.go`, `webhooks_clerk.go`, `health.go`.

## 4. Konvensi

**Penamaan**
- Go: package huruf kecil satu kata; file `snake_case.go`; tipe `PascalCase`; error sentinel `ErrXxx`; test `TestNamaSkenario`.
- Handler: `func (h *Handler) NamaAksi(w, r)` atau fungsi `func namaAksi(deps Deps) http.HandlerFunc`; pilih satu gaya dan konsisten (disarankan fungsi pembuat handler).
- Query sqlc: `-- name: KataKerjaObjek :one|:many|:exec|:execrows`, contoh `GetOrderForUpdate`, `ListOrdersByUser`.
- Migrasi: `NNNNN_nama.sql` dengan `-- +goose Up` dan `-- +goose Down`. Migrasi yang sudah di-commit tidak diubah.
- Svelte: komponen `PascalCase.svelte`; Astro: halaman `kebab-case` atau `[param]`; helper TS `camelCase`.
- Tabel `snake_case` jamak; kolom `snake_case`; JSON `camelCase`.

**JSON dan error**
- Semua respons JSON memakai `camelCase`. Waktu ISO-8601 UTC. Uang `number` rupiah penuh.
- Format error: `{"error":{"code":"out_of_stock","message":"Stok tidak mencukupi"}}`, dengan `details` opsional. Kode umum: `unauthorized` (401), `forbidden` (403), `not_found` (404), `validation_error` (400), `invalid_json` (400), `internal_error` (500). Kode domain tertulis di tabel bagian 7.
- Pesan error untuk pengguna berbahasa Indonesia.

**Pagination:** `limit` (default 20, maksimal 100) dan `offset` (default 0). Respons daftar: `{"items":[...],"total":N}`; `items` tidak pernah `null`.

**Transaksi:** semua operasi yang mengubah uang atau stok memakai `db.WithTx(ctx, pool, func(tx pgx.Tx) error {...})` dan `gen.New(tx)` di dalamnya. Panggilan jaringan ke provider tidak boleh dilakukan di dalam transaksi.

**Urutan lock (wajib, mencegah deadlock):** `orders` → `payments`/`shipments`/`return_requests` → `product_variants` (id naik) → `vouchers`. Checkout mengunci varian (id naik) lalu voucher. Pembatalan, refund dan retur mengunci order lalu varian (id naik); tidak ada yang mengunci voucher setelah varian kecuali checkout.

**Aturan import:** package di `internal/` selain `cmd/*` TIDAK BOLEH mengimpor `internal/payment/dummy` atau `internal/shipping/dummy`. Dicek oleh `make check-deps` (`go list -deps`). Hanya `cmd/api/main.go` yang memilih provider.

**Jam:** kode yang bergantung waktu menerima `Clock func() time.Time` supaya bisa dites.

**Opsi ukuran dan warna** (dari proyek lama; satu sumber di `backend/internal/catalog/options.go` dan `web/shared/src/types.ts`):
- Warna: `blue green red yellow purple orange pink brown gray black white`.
- Ukuran: `xs s m l xl xxl 34 35 36 37 38 39 40 41 42 43 44 45 46 47 48`.

**Aturan validasi (ringkasan)**
- Produk: `name` 1–120; `shortDescription` 1–60; `description` 1–5000; `weightGrams` 1–100000; minimal 1 varian; tiap warna terpakai punya gambar; `photos` maksimal 10 URL `https` tanpa duplikat (di `PUT`, tidak dikirim berarti galeri lama tetap).
- Varian: `sku` 1–64 `^[A-Za-z0-9._-]+$` unik; `price` 1–100000000; `stock` 0–100000.
- Kategori: `name` 1–100; `slug` 1–100 `^[a-z0-9]+(-[a-z0-9]+)*$`.
- Alamat: `recipientName` 2–100; `phone` digit saja 9–15 diawali `0` atau `62`; `address` 5–255; `district`, `city`, `province` 2–100; `postalCode` 5 digit; `areaId` opsional ≤100.
- User admin (dari proyek lama): `firstName`, `lastName`, `username` 2–50; `password` 8–50; email format valid.
- Keranjang/checkout: 1–50 item, `quantity` 1–20, tanpa `variantId` ganda di checkout.
- Retur: `description` 10–1000; `photoUrls` 0–3 dengan awalan `https://res.cloudinary.com/<cloud>/`; resi: kurir 2–50, nomor 3–50.
- Refund: `reason` 3–500; `amount` 1..sisa.

**Commit:** Conventional Commits (`feat:`, `fix:`, `chore:`, `docs:`, `refactor:`, `test:`), satu task satu commit, dengan scope opsional (`feat(order): ...`). Pesan commit memuat hasil verifikasi singkat. Tulis dalam bahasa netral untuk developer.

**Perintah:** `make check` menjalankan lint, test, `check-deps`, dan pengecekan web. Test backend memakai `go test -p 1`.

## 5. Schema database

DDL ini disalin ke tiga file migrasi goose: `00001_catalog.sql` (T03), `00002_commerce.sql` (T04), `00003_refund_return.sql` (T05). Pakai blok `-- +goose Up` dan `-- +goose Down`.

### 5.1 `00001_catalog.sql`

```sql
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
```

### 5.2 `00002_commerce.sql`

```sql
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
```

### 5.3 `00003_refund_return.sql`

```sql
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
```

Catatan: `CHECK (total = subtotal - item_discount + shipping_cost - shipping_discount)` menjaga rumus total di level database. Seed dan factory test harus mengisi angka yang konsisten.

## 6. Diagram status

Semua transisi diputuskan di satu fungsi per domain dan dites per pasangan: `order.CanTransition`, `payment.Rank`, `shipping.Rank`, status refund di `refund.Service`, `returns.CanTransition`.

### 6.1 Order

| Dari | Ke | Pemicu / pelaku | Efek samping |
|---|---|---|---|
| (baru) | `pending_payment` | checkout pelanggan | stok dipotong (`order_reserved`), voucher dicatat, payment `pending`, event `order_created` |
| `pending_payment` | `paid` | notifikasi pembayaran `paid` | payment `paid`, event `payment_paid`, email konfirmasi |
| `pending_payment` | `cancelled` | notifikasi `failed`/`expired`, job kedaluwarsa, provider gagal saat checkout | stok kembali (`order_released`), redemption dilepas, payment `failed`/`expired`, event `order_cancelled` |
| `paid` | `shipped` | admin membuat pengiriman | shipment dibuat, resi, event `shipment_created` |
| `shipped` | `delivered` | notifikasi pengiriman `delivered` | `delivered_at` diisi, event `order_delivered` |
| `paid`/`shipped`/`delivered` | `refunded` | refund `succeeded` yang membuat `refunded_amount == total` | payment `refunded`, restock sesuai pilihan, email refund |

Refund sebagian tidak mengubah status order; payment menjadi `partially_refunded`. Selain tabel di atas, transisi ditolak (`ErrInvalidTransition`).

### 6.2 Pembayaran

| Dari | Ke | Pemicu | Efek samping |
|---|---|---|---|
| `pending` | `paid` | notifikasi `paid` | lihat order di atas |
| `pending` | `failed` | notifikasi `failed`, provider gagal saat checkout | order `cancelled` |
| `pending` | `expired` | notifikasi `expired`, job kedaluwarsa | order `cancelled` |
| `paid` | `partially_refunded` | refund `succeeded` sebagian | `refunded_amount` bertambah |
| `paid`/`partially_refunded` | `refunded` | refund `succeeded` yang melunasi total | order `refunded` |

Notifikasi dengan peringkat status yang sama atau lebih rendah diabaikan (balas 200). Peringkat: `pending` 0; `paid`, `failed`, `expired` 1; `partially_refunded` 2; `refunded` 3. `failed`/`expired` setelah `paid` diabaikan. `paid` setelah order `cancelled` dicatat (event `payment_after_cancel` + log error) dan butuh penanganan manual.

### 6.3 Pengiriman

| Dari | Ke | Pemicu | Efek samping |
|---|---|---|---|
| (baru) | `shipped` (atau status provider) | admin membuat pengiriman | order `shipped` |
| `shipped` | `in_transit` | notifikasi | event `shipment_in_transit`; order tetap `shipped` |
| `shipped`/`in_transit` | `delivered` | notifikasi | order `delivered`, `delivered_at` |
| `pending`/`shipped`/`in_transit` | `failed` | notifikasi | event `shipment_failed`; order tetap `shipped` |

Peringkat: `pending` 0, `shipped` 1, `in_transit` 2, `delivered` 3. Notifikasi mundur atau sama diabaikan.

### 6.4 Refund

| Dari | Ke | Pemicu | Efek samping |
|---|---|---|---|
| (baru) | `pending` | admin membuat refund | jumlah mengurangi sisa refund; event `refund_created` |
| `pending` | `succeeded` | provider (langsung atau notifikasi) | `refunded_amount` naik, payment/order diperbarui, restock item, retur → `refunded` jika dari retur, email |
| `pending` | `failed` | provider menolak atau error | event `refund_failed`; sisa refund kembali |

`succeeded` dan `failed` bersifat final; pemanggilan `Finalize` ulang tidak mengubah apa pun.

### 6.5 Retur

| Dari | Ke | Pelaku | Syarat / efek samping |
|---|---|---|---|
| (baru) | `requested` | pelanggan | order `delivered`, dalam batas waktu, tidak ada retur aktif; email `ReturnRequested`; event `return_requested` |
| `requested` | `cancelled` | pelanggan | event `return_cancelled` |
| `requested` | `approved` | admin | catatan opsional; email; event `return_approved` |
| `requested` | `rejected` | admin | catatan wajib; email; event `return_rejected` |
| `approved` | `shipped_back` | pelanggan | kurir dan resi teks bebas; event `return_shipped_back` |
| `shipped_back` | `received` | admin | pilih restock per item; stok kembali (`return_restock`) sekali; email; event `return_received` |
| `received` | `refunded` | admin (refund) | refund `succeeded` lewat modul refund dengan `return_request_id`; email; event `return_refunded` |

Status aktif (satu per order): `requested`, `approved`, `shipped_back`, `received`.

### 6.6 Jenis `order_events.event_type`

`order_created`, `payment_paid`, `payment_failed`, `payment_expired`, `payment_after_cancel`, `order_cancelled`, `shipment_created`, `shipment_in_transit`, `shipment_failed`, `order_delivered`, `refund_created`, `refund_succeeded`, `refund_failed`, `stock_restocked`, `return_requested`, `return_approved`, `return_rejected`, `return_cancelled`, `return_shipped_back`, `return_received`, `return_refunded`.

## 7. Kontrak API

Akses: **publik** (tanpa login), **user** (login, 401 jika tidak), **admin** (login + role admin; 401 jika tidak login, 403 jika bukan admin), **webhook** (tanda tangan wajib), **dummy** (hanya jika provider dummy aktif). Semua path `/api/...` memakai JSON. Kolom Task menunjuk task yang membangun dan mengetes endpoint itu.

### 7.1 Tabel endpoint

| Method | Path | Akses | Query / body | Sukses | Error | Task |
|---|---|---|---|---|---|---|
| GET | `/health` | publik | - | 200 `{status}` | 503 `db_unavailable` | T09 |
| GET | `/api/categories` | publik | - | 200 `{items,total}` | - | T12 |
| POST | `/api/admin/categories` | admin | `{name,slug}` | 201 kategori | 400 `validation_error`, 409 `slug_taken` | T12 |
| PUT | `/api/admin/categories/{id}` | admin | `{name,slug}` | 200 kategori | 400, 404, 409 `slug_taken` | T12 |
| DELETE | `/api/admin/categories/{id}` | admin | - | 204 | 404, 409 `category_in_use` | T12 |
| GET | `/api/products` | publik | `category,search,sort,limit,offset` | 200 `{items,total}` | 400 | T16 |
| GET | `/api/products/{id}` | publik | - | 200 detail + varian | 404 | T16 |
| GET | `/api/banners` | publik | - | 200 `{items,total}` banner aktif | - | T76 |
| POST | `/api/admin/products` | admin | produk + `variants[]` | 201 detail | 400, 409 `sku_taken`, 422 `image_required` | T14 |
| GET | `/api/admin/products` | admin | `search,category,limit,offset` | 200 `{items,total}` | - | T14 |
| GET | `/api/admin/products/{id}` | admin | - | 200 detail | 404 | T14 |
| PUT | `/api/admin/products/{id}` | admin | data produk tanpa varian | 200 detail | 400, 404, 422 `image_required` | T15 |
| DELETE | `/api/admin/products/{id}` | admin | - | 204 | 404 | T15 |
| POST | `/api/admin/products/{id}/variants` | admin | `{sku,size,color,price,stock}` | 201 varian | 400, 404, 409 `sku_taken`/`variant_exists`, 422 `image_required` | T15 |
| PUT | `/api/admin/variants/{id}` | admin | `{sku,price}` | 200 varian | 400, 404, 409 `sku_taken` | T15 |
| DELETE | `/api/admin/variants/{id}` | admin | - | 204 | 404 | T15 |
| POST | `/api/cart/validate` | publik | `{items:[{variantId,quantity}]}` | 200 `{items}` | 400 | T17 |
| GET | `/api/admin/inventory/variants` | admin | `search,limit,offset` | 200 `{items,total}` | - | T18 |
| GET | `/api/admin/inventory/low-stock` | admin | - | 200 `{threshold,items,total}` | - | T18 |
| GET | `/api/admin/inventory/movements` | admin | `variantId,limit,offset` | 200 `{items,total}` | - | T18 |
| POST | `/api/admin/inventory/variants/{id}/adjust` | admin | `{delta,note}` | 200 `{variantId,stock}` | 400, 404, 409 `insufficient_stock` | T19 |
| POST | `/api/vouchers/check` | user | `{code,items,shippingCost}` | 200 pratinjau | 400, 422 `voucher_*` | T21 |
| GET | `/api/admin/banners` | admin | - | 200 `{items,total}` | - | T76 |
| GET | `/api/admin/banners/{id}` | admin | - | 200 banner | 404 | T76 |
| POST | `/api/admin/banners` | admin | banner | 201 banner | 400 | T76 |
| PUT | `/api/admin/banners/{id}` | admin | banner | 200 banner | 400, 404 | T76 |
| DELETE | `/api/admin/banners/{id}` | admin | - | 204 | 404 | T76 |
| GET | `/api/admin/vouchers` | admin | `limit,offset` | 200 `{items,total}` | - | T22 |
| GET | `/api/admin/vouchers/{id}` | admin | - | 200 voucher | 404 | T22 |
| POST | `/api/admin/vouchers` | admin | voucher | 201 voucher | 400, 409 `code_taken` | T22 |
| PUT | `/api/admin/vouchers/{id}` | admin | voucher tanpa `code` | 200 voucher | 400, 404 | T22 |
| DELETE | `/api/admin/vouchers/{id}` | admin | - | 204 | 404, 409 `voucher_in_use` | T22 |
| POST | `/api/shipping/rates` | user | `{address,items}` | 200 `{rates}` | 400, 502 `shipping_provider_error` | T26 |
| POST | `/api/checkout` | user | `{items,address,shipping,voucherCode}` | 201 `{orderId,total,payment}` | 400 `validation_error`/`variant_not_found`/`duplicate_variant`/`shipping_rate_not_found`/`email_required`/`total_not_payable`, 409 `out_of_stock`, 422 `voucher_*`, 502 `shipping_provider_error`/`payment_provider_error` | T29 |
| GET | `/api/orders` | user | `limit,offset` | 200 `{items,total}` | - | T34 |
| GET | `/api/orders/{id}` | user | - | 200 `OrderView` | 404 | T34 |
| GET | `/api/orders/{id}/payment` | user | - | 200 status pembayaran | 404 | T34 |
| GET | `/api/admin/orders` | admin | `status,q,limit,offset` | 200 `{items,total}` | 400 | T35 |
| GET | `/api/admin/orders/{id}` | admin | - | 200 `AdminOrderView` | 404 | T35 |
| POST | `/api/admin/orders/{id}/shipment` | admin | - | 201 shipment | 404, 409 `invalid_order_state`/`shipment_exists`, 502 | T36 |
| POST | `/api/admin/orders/{id}/shipment/simulate-next` | admin + dummy | - | 200 `{status}` | 404, 409 `no_next_status` | T36 |
| GET | `/api/admin/stats/orders-chart` | admin | - | 200 `{items}` (6 bulan) | - | T37 |
| GET | `/api/admin/dashboard` | admin | - | 200 ringkasan | - | T37 |
| POST | `/api/admin/orders/{id}/refunds` | admin | `{amount,reason,restockItems}` | 201 refund | 400, 404, 409 `invalid_order_state`, 422 `refund_exceeds_remaining`/`restock_exceeds` | T39 |
| POST | `/api/admin/orders/{id}/cancel-refund` | admin | `{reason}` | 201 refund | 400, 404, 409 `invalid_order_state` | T39 |
| POST | `/api/orders/{id}/returns` | user | retur | 201 `{id,orderId,status}` | 400, 404, 409 `order_not_returnable`/`return_window_closed`/`return_already_active`, 422 `return_quantity_exceeds`/`invalid_photo_url` | T40 |
| GET | `/api/returns` | user | `limit,offset` | 200 `{items,total}` | - | T41 |
| GET | `/api/returns/{id}` | user | - | 200 detail | 404 | T41 |
| POST | `/api/returns/{id}/cancel` | user | - | 200 `{id,status}` | 404, 409 `invalid_return_state` | T41 |
| POST | `/api/returns/{id}/ship-back` | user | `{courier,trackingNumber}` | 200 `{id,status}` | 400, 404, 409 `invalid_return_state` | T41 |
| GET | `/api/admin/returns` | admin | `status,limit,offset` | 200 `{items,total}` | 400 | T42 |
| GET | `/api/admin/returns/{id}` | admin | - | 200 detail + `suggestedRefund` | 404 | T42 |
| POST | `/api/admin/returns/{id}/approve` | admin | `{note?}` | 200 `{id,status}` | 404, 409 | T42 |
| POST | `/api/admin/returns/{id}/reject` | admin | `{note}` | 200 `{id,status}` | 400, 404, 409 | T42 |
| POST | `/api/admin/returns/{id}/receive` | admin | `{items:[{returnItemId,restock}]}` | 200 `{id,status}` | 404, 409, 422 `decisions_incomplete`/`restock_exceeds` | T43 |
| POST | `/api/admin/returns/{id}/refund` | admin | `{amount?,reason?}` | 201 refund | 404, 409, 422 `refund_exceeds_remaining` | T44 |
| GET | `/api/admin/users` | admin | `limit,offset` | 200 `{items,total}` | - | T45 |
| GET | `/api/admin/users/{id}` | admin | - | 200 user | 404 | T45 |
| POST | `/api/admin/users` | admin | user baru | 201 user | 400 | T45 |
| DELETE | `/api/admin/users/{id}` | admin | - | 204 | 404, 409 `cannot_delete_self` | T45 |
| POST | `/webhooks/payments/{provider}` (dummy: `/webhooks/payments/dummy`) | webhook | notifikasi bertanda tangan | 200 `{status:"ok"}` | 400 `amount_mismatch`/`invalid_notification`, 401, 404, 500 | T31 (refund async: T39) |
| POST | `/webhooks/shipping/{provider}` (dummy: `/webhooks/shipping/dummy`) | webhook | notifikasi bertanda tangan | 200 | 400 `invalid_notification`, 401, 404, 500 | T33 |
| POST | `/webhooks/clerk` | webhook | event Clerk (Svix) | 200 | 400 `invalid_signature`, 500 | T46 |
| GET | `/dummy/payments/{reference}` | dummy | `amount,return` | 200 HTML | - | T27 |
| POST | `/dummy/payments/{reference}/notify` | dummy | form `status,amount,return` | 303 redirect | 400 | T27 |

Route `/dummy/payments/*` dan `/api/admin/orders/{id}/shipment/simulate-next` hanya terdaftar jika provider terkait `dummy`. `sort` produk: `newest` (default), `oldest`, `price_asc`, `price_desc`.

### 7.2 Contoh JSON

**Produk (detail publik) `GET /api/products/1`**
```json
{"id":1,"name":"Kaos Polos","slug":"kaos-polos","shortDescription":"Kaos katun nyaman","description":"...","categorySlug":"kaos",
 "weightGrams":200,"images":{"black":"https://res.cloudinary.com/demo/image/upload/a.jpg"},"photos":[],"minPrice":99000,"maxPrice":119000,
 "variants":[{"id":1,"sku":"KP-M-BLK","size":"m","color":"black","price":99000,"stock":20},
             {"id":2,"sku":"KP-XL-BLK","size":"xl","color":"black","price":119000,"stock":0}],"createdAt":"2025-01-01T00:00:00Z"}
```

**Kategori `POST /api/admin/categories`:** `{"name":"Kaos","slug":"kaos"}` → 201 `{"id":1,"name":"Kaos","slug":"kaos"}`.

**Produk `POST /api/admin/products`:**
```json
{"name":"Kaos Polos","shortDescription":"Kaos katun nyaman","description":"Kaos katun 30s","categorySlug":"kaos","weightGrams":200,
 "images":{"black":"https://res.cloudinary.com/demo/image/upload/a.jpg"},
 "variants":[{"sku":"KP-M-BLK","size":"m","color":"black","price":99000,"stock":20},
             {"sku":"KP-XL-BLK","size":"xl","color":"black","price":119000,"stock":10}]}
```
Respons 201: seperti detail publik di atas. `PUT /api/admin/products/{id}` memakai body yang sama tanpa `variants` dan `slug` tidak berubah.

**Varian `POST /api/admin/products/{id}/variants`:** `{"sku":"KP-L-BLK","size":"l","color":"black","price":99000,"stock":5}` → 201 `{"id":3,"sku":"KP-L-BLK","size":"l","color":"black","price":99000,"stock":5}`. **`PUT /api/admin/variants/{id}`:** `{"sku":"KP-L-BLK","price":105000}` → 200 varian.

**Validasi keranjang `POST /api/cart/validate`**
```json
{"items":[{"variantId":1,"quantity":2},{"variantId":99,"quantity":1}]}
```
Respons:
```json
{"items":[{"variantId":1,"found":true,"name":"Kaos Polos","sku":"KP-M-BLK","size":"m","color":"black","image":"https://...","price":99000,"stock":20,"available":true},
          {"variantId":99,"found":false,"available":false}]}
```

**Penyesuaian stok `POST /api/admin/inventory/variants/1/adjust`:** `{"delta":-3,"note":"Barang rusak di gudang"}` → 200 `{"variantId":1,"stock":17}`. Item `GET .../movements`: `{"id":9,"variantId":1,"sku":"KP-M-BLK","delta":-3,"reason":"adjustment","stockAfter":17,"orderId":null,"returnRequestId":null,"adminUserId":"user_x","note":"Barang rusak di gudang","createdAt":"..."}`.

**Cek voucher `POST /api/vouchers/check`**
```json
{"code":"hemat10","items":[{"variantId":1,"quantity":2}],"shippingCost":15000}
```
Respons: `{"code":"HEMAT10","type":"percentage","subtotal":198000,"itemDiscount":19800,"shippingDiscount":0}`. Error: `422 {"error":{"code":"voucher_min_subtotal","message":"Belanja belum mencapai minimum untuk voucher ini"}}`.

**Voucher admin `POST /api/admin/vouchers`**
```json
{"code":"hemat10","type":"percentage","value":10,"maxDiscount":50000,"minSubtotal":0,
 "startsAt":"2025-01-01T00:00:00Z","endsAt":"2026-01-01T00:00:00Z","usageLimit":null,"perUserLimit":1,"isActive":true}
```
Respons 201: `{"id":1,"code":"HEMAT10",...,"usedCount":0}`.

**Cek ongkir `POST /api/shipping/rates`**
```json
{"address":{"recipientName":"Budi Santoso","phone":"081234567890","address":"Jl. Melati No. 5","district":"Coblong","city":"Bandung","province":"Jawa Barat","postalCode":"40132","areaId":""},
 "items":[{"variantId":1,"quantity":2}]}
```
Respons: `{"rates":[{"courier":"DUMMY","service":"REG","price":15000,"estimatedDays":"2-3"},{"courier":"DUMMY","service":"EXPRESS","price":28000,"estimatedDays":"1"}]}`.

**Checkout `POST /api/checkout`**
```json
{"items":[{"variantId":1,"quantity":2},{"variantId":5,"quantity":1}],
 "address":{"recipientName":"Budi Santoso","phone":"081234567890","address":"Jl. Melati No. 5","district":"Coblong","city":"Bandung","province":"Jawa Barat","postalCode":"40132","areaId":""},
 "shipping":{"courier":"DUMMY","service":"REG"},"voucherCode":"HEMAT10"}
```
Respons 201: `{"orderId":12,"total":205000,"payment":{"reference":"PAY-3fa9c2d1e4b7a850","redirectUrl":"http://localhost:8080/dummy/payments/PAY-3fa9c2d1e4b7a850?amount=205000&return=...","expiresAt":"2025-01-01T00:30:00Z"}}`. Respons 409:
```json
{"error":{"code":"out_of_stock","message":"Stok tidak mencukupi","details":{"items":[{"variantId":5,"requested":1,"available":0}]}}}
```

**Status pembayaran `GET /api/orders/12/payment`:** `{"orderId":12,"status":"pending","amount":205000,"expiresAt":"...","redirectUrl":"..."}`.

**Detail order (`OrderView`) `GET /api/orders/12`**
```json
{"id":12,"status":"delivered","createdAt":"...","deliveredAt":"...",
 "items":[{"id":3,"name":"Kaos Polos","sku":"KP-M-BLK","size":"m","color":"black","image":"https://...","price":99000,"quantity":2}],
 "subtotal":198000,"itemDiscount":19800,"shippingCost":15000,"shippingDiscount":0,"total":193200,"refundedAmount":0,"voucherCode":"HEMAT10",
 "address":{"recipientName":"Budi Santoso","phone":"081234567890","address":"Jl. Melati No. 5","district":"Coblong","city":"Bandung","province":"Jawa Barat","postalCode":"40132"},
 "shipment":{"courier":"DUMMY","service":"REG","trackingNumber":"DMY0123456789","status":"delivered"},
 "payment":{"status":"paid","expiresAt":"...","redirectUrl":null},
 "refunds":[{"id":1,"amount":50000,"status":"succeeded","reason":"...","createdAt":"..."}],
 "returns":[{"id":4,"status":"requested","createdAt":"..."}],
 "events":[{"type":"order_created","data":{},"createdAt":"..."}],
 "returnEligible":true,"returnDeadline":"2025-01-15T00:00:00Z"}
```
`AdminOrderView` = `OrderView` + `customerEmail`, `customerName`, `userId`, `refundableAmount`, `payment.provider`, `payment.reference`.

**Pengiriman `POST /api/admin/orders/12/shipment`** (tanpa body) → 201 `{"orderId":12,"courier":"DUMMY","service":"REG","trackingNumber":"DMY0123456789","status":"shipped"}`. **Simulasi** → 200 `{"status":"in_transit"}`.

**Grafik `GET /api/admin/stats/orders-chart`:** `{"items":[{"month":"2025-01","total":12,"successful":9}]}` (6 elemen). **Dashboard `GET /api/admin/dashboard`:** `{"recentOrders":[{"id":12,"status":"paid","total":193200,"customerEmail":"a@b.id","createdAt":"..."}],"recentProducts":[{"id":1,"name":"Kaos Polos","minPrice":99000,"maxPrice":119000,"createdAt":"..."}],"lowStock":{"threshold":5,"items":[{"variantId":2,"sku":"KP-XL-BLK","productName":"Kaos Polos","stock":0}]},"pendingReturns":3}`.

**Refund `POST /api/admin/orders/12/refunds`**
```json
{"amount":50000,"reason":"Barang cacat sebagian","restockItems":[{"orderItemId":3,"quantity":1}]}
```
Respons 201: `{"id":1,"orderId":12,"amount":50000,"status":"succeeded","reason":"Barang cacat sebagian","createdAt":"..."}`. **Batalkan & refund `POST /api/admin/orders/12/cancel-refund`:** `{"reason":"Pelanggan membatalkan"}` → 201 refund penuh.

**Pengajuan retur `POST /api/orders/12/returns`**
```json
{"items":[{"orderItemId":3,"quantity":1}],"reason":"damaged","description":"Jahitan lengan robek saat dibuka.",
 "photoUrls":["https://res.cloudinary.com/demo/image/upload/v1/retur1.jpg"]}
```
Respons 201: `{"id":4,"orderId":12,"status":"requested"}`. **Resi `POST /api/returns/4/ship-back`:** `{"courier":"JNE","trackingNumber":"JNE1234567890"}` → 200 `{"id":4,"status":"shipped_back"}`.

**Detail retur `GET /api/returns/4`**
```json
{"id":4,"orderId":12,"status":"approved","reason":"damaged","description":"Jahitan lengan robek saat dibuka.","photoUrls":["https://res.cloudinary.com/demo/image/upload/v1/retur1.jpg"],
 "adminNote":"Silakan kirim barang","courier":null,"trackingNumber":null,
 "items":[{"id":7,"orderItemId":3,"name":"Kaos Polos","size":"m","color":"black","quantity":1}],
 "timestamps":{"requestedAt":"...","approvedAt":"...","rejectedAt":null,"shippedBackAt":null,"receivedAt":null,"refundedAt":null,"cancelledAt":null}}
```
Detail admin menambah `customerEmail`, `order{total,subtotal,itemDiscount,refundableAmount}`, `suggestedRefund`.

**Review retur admin:** `POST .../approve` `{"note":"Silakan kirim barang"}`; `POST .../reject` `{"note":"Foto tidak sesuai"}`; `POST .../receive` `{"items":[{"returnItemId":7,"restock":true}]}`; `POST .../refund` `{"amount":89100,"reason":"Retur disetujui"}` (`amount` dan `reason` opsional). Respons status: `{"id":4,"status":"approved"}` dan seterusnya; refund → 201 seperti refund di atas.

**User admin `POST /api/admin/users`**
```json
{"firstName":"Budi","lastName":"Santoso","username":"budi_s","emailAddress":["budi@example.com"],"password":"rahasia123"}
```
Respons 201: `{"id":"user_2abc","firstName":"Budi","lastName":"Santoso","username":"budi_s","email":"budi@example.com","createdAt":"...","admin":false}` (password tidak pernah dikembalikan).

**Webhook dummy pembayaran `POST /webhooks/payments/dummy`**, header `X-Dummy-Signature: <hex HMAC-SHA256(DUMMY_PAYMENT_SECRET, body)>`:
`{"reference":"PAY-3fa9c2d1e4b7a850","status":"paid","amount":205000}`. Status: `paid`, `failed`, `expired`.

**Webhook dummy pengiriman `POST /webhooks/shipping/dummy`**, header `X-Dummy-Signature` dengan `DUMMY_SHIPPING_SECRET`: `{"trackingNumber":"DMY0123456789","status":"in_transit"}`.

**Webhook Clerk `POST /webhooks/clerk`** (header `svix-id`, `svix-timestamp`, `svix-signature`): `{"type":"user.created","data":{"first_name":"Budi","primary_email_address_id":"idn_1","email_addresses":[{"id":"idn_1","email_address":"budi@example.com"}]}}`.

## 8. Alur penting

Notasi: `[TX]` = satu `db.WithTx`; `lock(x)` = `SELECT ... FOR UPDATE`. Urutan lock di bagian 4 berlaku di semua alur.

### 8.1 Checkout sampai `paid`
1. Client memanggil `POST /api/shipping/rates`, memilih tarif, (opsional) `POST /api/vouchers/check`.
2. `POST /api/checkout`: validasi input dan alamat; ambil berat dari varian, panggil `shipping.Rates`, cari tarif `(courier, service)`; ongkir = harga tarif.
3. `[TX]`: `lock` varian (`ORDER BY id`) → kekurangan stok? kumpulkan semua, rollback, 409 → hitung subtotal dari harga terkunci → jika ada voucher: `Claim` (lock voucher, validasi, hitung diskon) → `ComputeTotals` → insert `orders` (`pending_payment`), `order_items` (snapshot), `voucher_redemptions` (`Record`), `payments` (`pending`, `reference=PAY-...`, `expires_at=now+PAYMENT_TTL`) → `inventory.ApplyAll` (`order_reserved`) → event `order_created`.
4. Setelah commit: `payment.CreatePayment` (di luar transaksi) → simpan `redirect_url`, `provider_reference`. Respons 201 dengan URL redirect.
5. Pelanggan membayar di halaman provider. Provider memanggil webhook. `ApplyPayment` (`[TX]`: lock order → lock payment; status `paid` → order `paid`, payment `paid`, event). Setelah commit: email konfirmasi.

### 8.2 Stok habis saat checkout (dua pembeli, stok terakhir)
- Kedua request menjalankan langkah 3 bersamaan. Request pertama yang mendapat `lock` varian melanjutkan; kedua menunggu di `lock`. Setelah pertama commit, kedua melihat `stock = 0` → mengumpulkan `OutOfStockError` → rollback → 409 `out_of_stock` dengan daftar varian (`requested`, `available`). Tidak ada order, voucher atau stok yang berubah. Pengaman kedua: `inventory.Apply` memakai `UPDATE ... WHERE stock + delta >= 0`, dan constraint `stock >= 0`.

### 8.3 Voucher mencapai kuota bersamaan
- Dalam transaksi checkout, `Claim` mengunci baris voucher (`FOR UPDATE`) sebelum menghitung pemakaian aktif. Dua checkout bersamaan diserialkan di lock itu; yang kedua menghitung ulang setelah yang pertama commit dan mendapat `voucher_usage_limit`. Transaksi kedua rollback penuh (stok tidak terpotong).

### 8.4 Pembayaran gagal atau kedaluwarsa
- **Webhook** `failed`/`expired`: `[TX]` lock order → lock payment → jika order `pending_payment`: `cancelInTx` (order `cancelled`, payment `failed`/`expired`, stok kembali lewat `ApplyAll(+qty, order_released)`, `voucher.Release`, event). Jika order sudah bukan `pending_payment`, tidak ada yang berubah (200).
- **Job** tiap 1 menit: `[TX]` pilih order dengan `payments.status='pending' AND expires_at < now` memakai `FOR UPDATE OF o SKIP LOCKED`, lalu `cancelInTx` untuk tiap order. Webhook dan job yang bersamaan aman: yang kedua melihat status bukan `pending_payment` dan tidak melakukan apa-apa, jadi stok dan voucher kembali tepat sekali.
- `paid` yang datang setelah order `cancelled`: dicatat sebagai event `payment_after_cancel` dan `slog.Error`; admin menangani manual (di luar lingkup).

### 8.5 Provider pembayaran gagal saat checkout
- Order sudah commit (langkah 3). `CreatePayment` error → `CancelUnpaid(failed, payment_provider_error)` memakai logika yang sama dengan 8.4 → respons 502 `payment_provider_error`. Jika proses mati sebelum kompensasi, job kedaluwarsa membatalkan order itu setelah `expires_at`.

### 8.6 Pengiriman sampai `delivered`
1. Admin `POST /api/admin/orders/{id}/shipment`. `[TX1]`: lock order; harus `paid`; belum ada shipment; baca alamat dan item. Lepas transaksi.
2. `shipping.CreateShipment` (di luar transaksi) → resi.
3. `[TX2]`: lock order; cek masih `paid`; insert `shipments`; order `paid → shipped`; event `shipment_created`. Jika TX2 gagal setelah provider sukses, resi di-log (kasus langka).
4. Notifikasi `in_transit` → shipment `in_transit` (order tetap `shipped`). Notifikasi `delivered` → order `delivered`, `delivered_at = now`. Notifikasi ganda/mundur diabaikan.
5. Dummy: admin menekan "Simulasikan status berikutnya"; backend menandatangani dan mem-POST notifikasi ke webhook-nya sendiri.

### 8.7 Refund sebagian dan penuh
1. `[TX1]`: lock order; status `paid`/`shipped`/`delivered`; `sisa = total − refund succeeded − refund pending`; `amount ≤ sisa`; `restock` ≤ `quantity − restocked_qty − restock pending`; insert `refunds` (`pending`) dan `refund_items`. Commit.
2. `payment.Refund` dengan `RefundKey = "refund-<id>"` (di luar transaksi). Error → `failed`.
3. `[TX2]`: lock order; lock refund; jika bukan `pending`, selesai (idempotent). `succeeded`: `refunded_amount += amount`; payment `partially_refunded`/`refunded`; bila `refunded_amount == total` order → `refunded`; restock tiap item (`ApplyAll(+qty, refund_restock)`, `restocked_qty += qty`) HANYA di langkah ini; event; email.
4. Dengan restock: stok kembali sebesar jumlah yang dipilih. Tanpa restock: stok tidak berubah. Voucher tidak dikembalikan.
5. Dua refund bersamaan melebihi total: `lock(order)` mengantri; yang kedua melihat `pending` yang pertama pada sisa dan ditolak `refund_exceeds_remaining`.
6. "Batalkan & refund" (order `paid`): refund penuh sisa + restock semua item sisa lewat alur yang sama; order jadi `refunded`.

### 8.8 Retur sampai `refunded`
1. Pelanggan `POST /api/orders/{id}/returns`: `[TX]` lock order; milik user (jika tidak, 404); status `delivered`; `now ≤ delivered_at + RETURN_WINDOW_DAYS` (jika tidak 409 `return_window_closed`); jumlah per item ≤ dibeli − Σ retur non-rejected/non-cancelled; insert retur dan item (unique index menolak retur aktif kedua). Email.
2. Admin `approve` (atau `reject` dengan catatan; atau pelanggan `cancel` saat `requested`).
3. Pelanggan `ship-back` mengisi kurir dan resi (`approved → shipped_back`).
4. Admin `receive`: `[TX]` lock order → lock retur → varian (id naik): untuk item `restock=true` stok kembali (`return_restock`) dan `restocked_qty` naik; status `received`. Dipanggil dua kali: yang kedua 409, stok naik sekali.
5. Admin `refund`: jumlah default = saran pro-rata; `refund.Create` dengan `return_request_id` tanpa restock (restock sudah di langkah 4). Saat refund `succeeded`, retur → `refunded` dan email dikirim.
6. Di luar batas waktu: 409 `return_window_closed`. Setelah retur `rejected`/`cancelled`, pelanggan boleh mengajukan lagi (selama jumlah masih tersisa).

### 8.9 Saran refund pro-rata (order dengan voucher)
Untuk tiap item retur: `floor(unit_price × qty × (subtotal − item_discount) / subtotal)`; jumlahkan; batasi dengan sisa yang bisa direfund. Ongkir tidak ikut. Contoh: subtotal 198.000 (2 × 99.000), `HEMAT10` memotong 19.800; retur 1 item → `floor(99000 × 1 × 178200 / 198000) = 89.100`. Hitung dengan `math/big` (kalikan dulu, bagi terakhir).

### 8.10 Notifikasi ganda
Webhook pembayaran dan pengiriman membandingkan peringkat status; yang sama atau lebih rendah diabaikan dan dibalas 200. Webhook Clerk memakai `webhook_events` (`INSERT ... ON CONFLICT DO NOTHING`); baris yang sudah ada → 200 tanpa email. Jika pengiriman email gagal, baris dihapus dan dibalas 500 agar Svix mengirim ulang.

### 8.11 Clerk `user.created` → email
`POST /webhooks/clerk` → verifikasi Svix pada body mentah → `INSERT webhook_events` → ambil email utama (`primary_email_address_id`) → `mail.Welcome` → 200.

## 9. Panduan integrasi provider nyata

Bagian ini disalin ke `docs/INTEGRATIONS.md` di task T73. Isinya panduan, bukan implementasi. Cocokkan nama field dengan dokumentasi resmi saat mengimplementasikan; bagian yang belum diverifikasi ditandai `VERIFIKASI SAAT IMPLEMENTASI`.

### 9.1 Interface payment (`backend/internal/payment/payment.go`)

```go
package payment

type CreateRequest struct {
	Reference string    // referensi unik kita ("PAY-..."); dipakai sebagai order_id (Midtrans) / external_id (Xendit)
	Amount    int64     // rupiah penuh
	ExpiresAt time.Time
	ReturnURL string
	Customer  Customer
	Items     []Item
}
type Customer struct{ Name, Email, Phone string }
type Item struct{ Name string; Price int64; Quantity int }
type Payment struct{ ProviderRef, RedirectURL string; ExpiresAt time.Time }

type Kind string
const (KindPayment Kind = "payment"; KindRefund Kind = "refund")
type Notification struct {
	Kind      Kind
	Reference string // referensi pembayaran kita
	Status    string // status internal pembayaran, atau pending|succeeded|failed untuk KindRefund
	RefundRef string
	Amount    int64
	Raw       []byte
}
type RefundRequest struct {
	Reference, ProviderRef string
	RefundKey              string // "refund-<id>", stabil untuk retry
	Amount                 int64
	Reason                 string
}
type RefundResult struct{ Reference, Status string } // pending|succeeded|failed

type Provider interface {
	Name() string
	CreatePayment(ctx context.Context, req CreateRequest) (Payment, error)
	ParseNotification(r *http.Request) (Notification, error) // verifikasi tanda tangan + parse; ErrInvalidSignature jika salah
	Refund(ctx context.Context, req RefundRequest) (RefundResult, error) // error = pasti tidak diterima
}
```
Status internal pembayaran: `pending`, `paid`, `failed`, `expired`, `partially_refunded`, `refunded`.

### 9.2 Interface shipping (`backend/internal/shipping/shipping.go`)

```go
package shipping

type Origin struct{ City, PostalCode string }
type Address struct{ RecipientName, Phone, Address, District, City, Province, PostalCode, AreaID string }
type Item struct{ Name string; Value int64; WeightGrams, Quantity int }
type RateRequest struct{ Origin Origin; Destination Address; WeightGrams int; Items []Item }
type Rate struct{ Courier, Service string; Price int64; EstimatedDays string }
type ShipmentRequest struct {
	Reference        string
	Origin           Origin
	Destination      Address
	Courier, Service string
	Items            []Item
}
type Shipment struct{ TrackingNumber, ProviderRef string; Status Status }
type Notification struct{ TrackingNumber, ProviderRef string; Status Status; Raw []byte }

type Provider interface {
	Name() string
	Rates(ctx context.Context, req RateRequest) ([]Rate, error)
	CreateShipment(ctx context.Context, req ShipmentRequest) (Shipment, error)
	ParseNotification(r *http.Request) (Notification, error)
}
```
Status internal pengiriman: `pending`, `shipped`, `in_transit`, `delivered`, `failed`. `Area ID` (`Address.AreaID`) dipakai Biteship untuk tarif yang akurat.

### 9.3 Pemetaan status Midtrans → status internal pembayaran

Sumber: https://docs.midtrans.com/docs/https-notification-webhooks dan https://docs.midtrans.com/reference/refund-transaction.

| `transaction_status` (+ `fraud_status`) | Status internal | Catatan |
|---|---|---|
| `capture` + `fraud_status=accept` | `paid` | kartu kredit |
| `capture` + `fraud_status=challenge` | `pending` | menunggu review merchant; jangan menandai `paid` |
| `settlement` | `paid` | semua metode non-kartu |
| `pending` | `pending` | |
| `authorize` | `pending` | pra-otorisasi kartu |
| `deny` | `failed` | |
| `cancel` | `failed` | dibatalkan sebelum settlement |
| `failure` | `failed` | |
| `expire` | `expired` | |
| `refund` | notifikasi refund (`KindRefund`, `succeeded`) | refund penuh |
| `partial_refund` | notifikasi refund (`KindRefund`, `succeeded`) | refund sebagian |

Pemetaan refund: pemanggilan `POST /v2/{order_id}/refund` yang diterima → `pending` (menunggu notifikasi) atau `succeeded` jika respons sudah final; error yang jelas ditolak (4xx) → error (→ `failed`).

**Verifikasi signature Midtrans (notifikasi HTTP):** `signature_key == lowercase_hex(SHA512(order_id + status_code + gross_amount + ServerKey))`, dengan `gross_amount` persis string di body (misal `"154600.00"`). Bandingkan dengan `subtle.ConstantTimeCompare`. Parse jumlah dari `gross_amount` (buang bagian desimal) untuk `Notification.Amount`.

**Refund via API Midtrans:** `POST {BASE_URL}/v2/{order_id | transaction_id}/refund` dengan `refund_key` (idempoten; gunakan `RefundKey`), `amount`, `reason`. Menurut dokumentasi, refund via API hanya untuk `credit_card`, `gopay`, `shopeepay`, `dana`, `ovo`, `QRIS`, `kredivo`, `akulaku`, dan hanya untuk transaksi `settlement`; transaksi `pending`/`authorize`/`capture` memakai API Cancel. Virtual account dan transfer bank tidak bisa direfund lewat API: adapter mengembalikan error yang jelas (refund `failed`) dan admin mentransfer manual. Setiap metode punya batas waktu refund (mis. OVO 7 hari, DANA 45 hari, Kredivo 14 hari); aktivasi refund mungkin perlu diminta ke Midtrans. Pembuatan pembayaran dengan Snap: `POST /snap/v1/transactions` (`transaction_details.order_id = Reference`, `gross_amount`, `expiry`, `customer_details`, `item_details`) mengembalikan `redirect_url`. VERIFIKASI SAAT IMPLEMENTASI: URL dan field Snap di https://docs.midtrans.com/reference/snap-api (belum diperiksa saat rencana ini ditulis).

### 9.4 Pemetaan status Biteship → status internal pengiriman

Sumber status: https://biteship.com/en/docs/api/trackings/status. Webhook: https://biteship.com/en/docs/api/webhook/overview (event `order.status`, `order.price`, `order.waybill_id`).

| Status Biteship | Status internal |
|---|---|
| `confirmed`, `allocated`, `pickingUp` | `pending` |
| `picked` | `shipped` |
| `inTransit`, `droppingOff` | `in_transit` |
| `delivered` | `delivered` |
| `onHold` | tidak mengubah status (catat event) |
| `rejected`, `courierNotFound`, `cancelled`, `disposed` | `failed` |
| `returnInTransit`, `returned` | `failed` (catat event; order ditangani manual lewat retur/refund) |

Catatan: contoh body webhook di dokumentasi memakai field `event`, `courier_waybill_id`, `courier_tracking_id`, `order_id`, `status`. Penulisan nilai `status` pada webhook (camelCase atau snake_case) VERIFIKASI SAAT IMPLEMENTASI dengan webhook uji dari dashboard Biteship. Biteship **tidak** memakai HMAC: webhook dapat diberi *signature key dan secret* yang dikirim sebagai header (nama header = key, nilainya = secret). Adapter membandingkan nilai header dengan `BITESHIP_WEBHOOK_SECRET` (`subtle.ConstantTimeCompare`). Header `X-Biteship-Delivery-Id` stabil antar retry dan bisa dipakai membuang duplikat. Permintaan verifikasi saat webhook didaftarkan berbadan kosong dan harus dibalas 2xx; adapter harus menangani body kosong tanpa error (balas 200). Endpoint harus membalas 2xx dalam 45 detik.

Tarif dan order: `POST https://api.biteship.com/v1/rates/couriers` (asal dan tujuan lewat `*_area_id` atau kode pos, `couriers`, `items[{name,value,weight,quantity}]`) dan `POST https://api.biteship.com/v1/orders`. Otorisasi memakai API key di header `authorization`. VERIFIKASI SAAT IMPLEMENTASI: nama field dan format header di https://biteship.com/en/docs/api/ (belum diperiksa saat rencana ini ditulis).

### 9.5 Langkah membuat adapter baru

1. Buat package `backend/internal/payment/midtrans/` (atau `shipping/biteship/`) berisi `provider.go` yang mengimplementasikan interface, dan `provider_test.go`. Package ini tidak boleh diimpor oleh domain.
2. Tambahkan `case "midtrans":` pada `switch cfg.PaymentProvider` di `cmd/api/main.go` (satu-satunya tempat wiring), dan izinkan nilai itu di `config.Load`.
3. Tambah env di `internal/config` dan `backend/.env.example` (mis. `MIDTRANS_SERVER_KEY`, `MIDTRANS_BASE_URL`, `BITESHIP_API_KEY`, `BITESHIP_WEBHOOK_SECRET`) dan tabel env di README.
4. Daftarkan rute webhook: router memasang `/webhooks/payments/{Name()}` otomatis dari `Provider.Name()`. Tidak perlu mengubah handler.
5. Tes wajib: (a) tanda tangan valid/invalid; (b) setiap baris tabel pemetaan status; (c) `CreatePayment`/`Rates` dengan `httptest.Server` palsu; (d) refund sukses, ditolak, dan hasil `pending`; (e) idempotensi (notifikasi yang sama dua kali menghasilkan hasil parse yang sama); (f) `make check-deps` lulus (domain tidak mengimpor adapter).
6. Uji di sandbox provider dengan tunnel ke `localhost:8080` sebelum dipakai produksi.

## 10. Environment variable

### 10.1 Backend (`backend/.env.example`)

| Nama | Wajib | Contoh | Kegunaan |
|---|---|---|---|
| `APP_ENV` | opsional | `development` | label lingkungan untuk log |
| `HTTP_ADDR` | opsional | `:8080` | alamat listen |
| `DATABASE_URL` | wajib | `postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable` | koneksi PostgreSQL |
| `TEST_DATABASE_URL` | hanya test | `postgres://ecommerce:ecommerce@localhost:5432/ecommerce_test?sslmode=disable` | database test (nama harus berakhiran `_test`) |
| `PUBLIC_BASE_URL` | wajib | `http://localhost:8080` | URL publik backend (halaman dummy, webhook) |
| `STORE_URL` | wajib | `http://localhost:4321` | URL store (redirect pembayaran, CORS) |
| `ADMIN_URL` | wajib | `http://localhost:4322` | URL admin (CORS) |
| `CORS_ALLOWED_ORIGINS` | opsional | `http://localhost:4321,http://localhost:4322` | default `STORE_URL,ADMIN_URL` |
| `CLERK_SECRET_KEY` | wajib | `sk_test_...` | Clerk Backend API dan verifikasi token |
| `CLERK_WEBHOOK_SECRET` | wajib | `whsec_...` | verifikasi webhook Clerk (Svix) |
| `SMTP_HOST` | wajib | `localhost` | server SMTP |
| `SMTP_PORT` | wajib | `1025` | port SMTP (Mailpit) |
| `SMTP_USER` / `SMTP_PASS` | opsional | kosong | autentikasi SMTP |
| `SMTP_FROM` | wajib | `Toko <no-reply@toko.local>` | pengirim |
| `PAYMENT_PROVIDER` | opsional | `dummy` | provider pembayaran (default `dummy`) |
| `SHIPPING_PROVIDER` | opsional | `dummy` | provider pengiriman (default `dummy`) |
| `DUMMY_PAYMENT_SECRET` | wajib jika provider dummy | `dev-payment-secret` | kunci HMAC webhook dummy pembayaran |
| `DUMMY_SHIPPING_SECRET` | wajib jika provider dummy | `dev-shipping-secret` | kunci HMAC webhook dummy pengiriman |
| `PAYMENT_TTL` | opsional | `30m` | umur pembayaran sebelum kedaluwarsa |
| `STORE_ORIGIN_CITY` | wajib | `Bandung` | kota asal pengiriman |
| `STORE_ORIGIN_POSTAL_CODE` | wajib | `40111` | kode pos asal |
| `LOW_STOCK_THRESHOLD` | opsional | `5` | batas stok menipis |
| `RETURN_WINDOW_DAYS` | opsional | `7` | batas hari pengajuan retur |
| `CLOUDINARY_CLOUD_NAME` | wajib | `demo` | validasi URL foto retur |

### 10.2 Store (`web/store/.env.example`)

| Nama | Wajib | Contoh | Kegunaan |
|---|---|---|---|
| `PUBLIC_CLERK_PUBLISHABLE_KEY` | wajib | `pk_test_...` | Clerk di browser |
| `CLERK_SECRET_KEY` | wajib | `sk_test_...` | Clerk di server Astro |
| `PUBLIC_CLERK_SIGN_IN_URL` | opsional | `/sign-in` | halaman masuk |
| `PUBLIC_CLERK_SIGN_UP_URL` | opsional | `/sign-up` | halaman daftar |
| `API_URL` | wajib | `http://localhost:8080` | URL backend dari server Astro |
| `PUBLIC_API_URL` | wajib | `http://localhost:8080` | URL backend dari browser |
| `PUBLIC_CLOUDINARY_CLOUD_NAME` | wajib | `demo` | upload foto retur |
| `PUBLIC_CLOUDINARY_UPLOAD_PRESET` | wajib | `ecommerce_unsigned` | preset unsigned |

### 10.3 Admin (`web/admin/.env.example`)

| Nama | Wajib | Contoh | Kegunaan |
|---|---|---|---|
| `PUBLIC_CLERK_PUBLISHABLE_KEY` | wajib | `pk_test_...` | Clerk di browser |
| `CLERK_SECRET_KEY` | wajib | `sk_test_...` | Clerk di server Astro |
| `PUBLIC_CLERK_SIGN_IN_URL` | opsional | `/sign-in` | halaman masuk |
| `API_URL` | wajib | `http://localhost:8080` | URL backend dari server Astro |
| `PUBLIC_API_URL` | wajib | `http://localhost:8080` | URL backend dari browser |
| `PUBLIC_CLOUDINARY_CLOUD_NAME` | wajib | `demo` | upload gambar produk |
| `PUBLIC_CLOUDINARY_UPLOAD_PRESET` | wajib | `ecommerce_unsigned` | preset unsigned |
| `PUBLIC_SHIPPING_SIMULATION` | opsional | `true` | tampilkan tombol simulasi pengiriman (hanya jika backend memakai provider dummy) |

## 11. Snippet integrasi yang tidak trivial

Setiap snippet punya URL sumber. Bagian bertanda `VERIFIKASI SAAT IMPLEMENTASI` harus dicocokkan dengan versi paket yang terpasang (`go doc ...` atau dokumentasi terbaru) sebelum dipakai.

### 11.1 Middleware Clerk di Go dengan custom claims role
Sumber: https://pkg.go.dev/github.com/clerk/clerk-sdk-go/v2/http (fungsi `WithHeaderAuthorization`, `CustomClaimsConstructor`, `AuthorizationFailureHandler`). VERIFIKASI SAAT IMPLEMENTASI: field `Custom` pada `clerk.SessionClaims` (`go doc github.com/clerk/clerk-sdk-go/v2.SessionClaims`).
```go
type customClaims struct {
	Metadata struct{ Role string `json:"role"` } `json:"metadata"`
	Email    string                              `json:"email"`
	Name     string                              `json:"name"`
}

// Pasang sekali di router; token tidak valid dijawab 401 JSON versi kita.
func ClerkMiddleware(unauthorized http.Handler) func(http.Handler) http.Handler {
	return clerkhttp.WithHeaderAuthorization(
		clerkhttp.CustomClaimsConstructor(func(context.Context) any { return &customClaims{} }),
		clerkhttp.AuthorizationFailureHandler(unauthorized),
	)
}

func principalFrom(r *http.Request) (Principal, bool) {
	claims, ok := clerk.SessionClaimsFromContext(r.Context())
	if !ok {
		return Principal{}, false
	}
	p := Principal{UserID: claims.Subject}
	if cc, ok := claims.Custom.(*customClaims); ok {
		p.Email, p.Name, p.Admin = cc.Email, cc.Name, cc.Metadata.Role == "admin"
	}
	return p, true
}
// RequireUser: !ok → 401. RequireAdmin: !ok → 401; !p.Admin → 403.
```

### 11.2 Verifikasi Svix (webhook Clerk)
Sumber: https://pkg.go.dev/github.com/svix/svix-webhooks/go
```go
wh, err := svix.NewWebhook(cfg.ClerkWebhookSecret) // sekali di main
// handler:
payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
if err != nil || wh.Verify(payload, r.Header) != nil {
	WriteError(w, ErrBadRequest("invalid_signature", "tanda tangan tidak valid"))
	return
}
eventID := r.Header.Get("svix-id")
```

### 11.3 HMAC webhook dummy
Sumber: https://pkg.go.dev/crypto/hmac
```go
func Sign(secret string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

func Verify(secret string, body []byte, sigHex string) bool {
	got, err := hex.DecodeString(sigHex)
	if err != nil {
		return false
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return hmac.Equal(got, m.Sum(nil))
}
// Header: X-Dummy-Signature: <hex>
```

### 11.4 Wiring pemilihan provider (`cmd/api/main.go`)
```go
var (
	payProv   payment.Provider
	payPages  http.Handler
	shipProv  shipping.Provider
	simulator shipping.Simulator
)
switch cfg.PaymentProvider {
case "dummy":
	p := paydummy.New(cfg.DummyPaymentSecret, cfg.PublicBaseURL, cfg.StoreURL, cfg.PublicBaseURL+"/webhooks/payments/dummy")
	payProv, payPages = p, p.Handler()
default:
	log.Fatalf("PAYMENT_PROVIDER tidak dikenal: %q", cfg.PaymentProvider)
}
switch cfg.ShippingProvider {
case "dummy":
	s := shipdummy.New(cfg.DummyShippingSecret, cfg.PublicBaseURL+"/webhooks/shipping/dummy")
	shipProv, simulator = s, s // s mengimplementasikan shipping.Simulator
default:
	log.Fatalf("SHIPPING_PROVIDER tidak dikenal: %q", cfg.ShippingProvider)
}
```

### 11.5 `WithTx` pgx, stok atomik, dan `SKIP LOCKED`
Sumber: https://pkg.go.dev/github.com/jackc/pgx/v5 dan https://www.postgresql.org/docs/current/sql-select.html#SQL-FOR-UPDATE-SHARE
```go
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) (err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()
	if err = fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}
```
```sql
-- name: ApplyStockDelta :one
UPDATE product_variants SET stock = stock + @delta, updated_at = now()
WHERE id = @id AND stock + @delta >= 0
RETURNING stock;

-- name: ListExpiredPendingOrders :many
SELECT o.id FROM orders o JOIN payments p ON p.order_id = o.id
WHERE o.status = 'pending_payment' AND p.status = 'pending' AND p.expires_at < @now
ORDER BY p.expires_at LIMIT 50
FOR UPDATE OF o SKIP LOCKED;
```

### 11.6 `@clerk/astro` dan penjaga admin
Sumber: https://clerk.com/docs/astro/getting-started/quickstart dan https://clerk.com/docs/references/astro/clerk-middleware. VERIFIKASI SAAT IMPLEMENTASI (versi `@clerk/astro` terpasang; pada v4 `createRouteMatcher` sudah dihapus).
```js
// astro.config.mjs
import { defineConfig } from "astro/config";
import node from "@astrojs/node";
import svelte from "@astrojs/svelte";
import clerk from "@clerk/astro";
import tailwindcss from "@tailwindcss/vite";
export default defineConfig({
  output: "server",
  adapter: node({ mode: "standalone" }),
  integrations: [clerk(), svelte()],
  vite: { plugins: [tailwindcss()], ssr: { noExternal: ["@core/shared"] } },
  server: { port: 4322 },
});
```
```ts
// src/middleware.ts: lapisan pertama, pencocokan path polos
import { clerkMiddleware } from "@clerk/astro/server";
export const onRequest = clerkMiddleware((auth, context) => {
  const { pathname } = new URL(context.request.url);
  if (pathname === "/unauthorized" || pathname.startsWith("/sign-in")) return;
  const a = auth();
  if (!a.isAuthenticated) return a.redirectToSignIn();
});
```
```ts
// src/lib/guard.ts: lapisan utama, dipanggil di baris pertama setiap halaman
import type { AstroGlobal } from "astro";
export function guardAdmin(Astro: AstroGlobal): Response | undefined {
  const a = Astro.locals.auth();
  if (!a.isAuthenticated) return a.redirectToSignIn();
  const role = (a.sessionClaims as { metadata?: { role?: string } } | null)?.metadata?.role;
  if (role !== "admin") return Astro.redirect("/unauthorized");
}
// di halaman: const denied = guardAdmin(Astro); if (denied) return denied;
```

### 11.7 Mengambil token di Astro dan di island Svelte
Sumber: https://clerk.com/docs/references/astro/clerk-middleware (`Astro.locals.auth()`); untuk browser https://clerk.com/docs/reference/javascript/overview. VERIFIKASI SAAT IMPLEMENTASI: bentuk `getToken` pada `locals.auth()` dan keberadaan `window.Clerk` setelah `@clerk/astro` dimuat.
```ts
// server (halaman .astro)
const { getToken } = Astro.locals.auth();
const token = await getToken();
const data = await apiFetch<Page<OrderSummary>>(import.meta.env.API_URL, "/api/orders", { token });
```
```ts
// browser (island Svelte), src/lib/api.ts
export async function clientToken(): Promise<string | null> {
  const clerk = (window as unknown as { Clerk?: { load?: () => Promise<void>; session?: { getToken: () => Promise<string | null> } } }).Clerk;
  if (!clerk) return null;
  await clerk.load?.();
  return (await clerk.session?.getToken()) ?? null;
}
export async function clientApi<T>(path: string, opts: Parameters<typeof apiFetch>[2] = {}) {
  return apiFetch<T>(import.meta.env.PUBLIC_API_URL, path, { ...opts, token: await clientToken() });
}
```

### 11.8 Unsigned upload Cloudinary
Sumber: https://cloudinary.com/documentation/upload_images#unsigned_upload
```ts
export async function uploadToCloudinary(file: File, o: { cloudName: string; uploadPreset: string }): Promise<string> {
  const form = new FormData();
  form.append("file", file);
  form.append("upload_preset", o.uploadPreset);
  const res = await fetch(`https://api.cloudinary.com/v1_1/${o.cloudName}/image/upload`, { method: "POST", body: form });
  if (!res.ok) throw new Error("Gagal mengunggah gambar");
  return (await res.json()).secure_url as string;
}
```

## 12. Strategi test

**Backend**
- `go test -p 1 ./...` terhadap PostgreSQL asli (`make up`). Database `ecommerce_test` dibuat oleh `docker/initdb/01-test-db.sql`. `testutil.NewDB(t)` mengatur ulang skema sekali per proses, menjalankan migrasi goose, dan `TRUNCATE ... RESTART IDENTITY CASCADE` di setiap test. Test menolak berjalan jika nama database tidak berakhiran `_test`.
- Fake: `auth.Fake` (token → Principal), `auth.FakeDirectory`, `mail.Fake`, `payment.Fake`, `shipping.Fake`, jam yang disuntik (`Clock`). Provider `dummy` dites langsung (tanda tangan, tarif, halaman).
- Wajib ada (satu per baris, nama contoh di task terkait):
  - tiap handler: 401 (tanpa token), 403 (user biasa untuk rute admin), validasi 400
  - transisi status (semua pasangan) untuk order dan retur
  - idempotensi webhook pembayaran, pengiriman, Clerk
  - total dengan tiap tipe voucher, batas `max_discount`, diskon tak melebihi subtotal/ongkir
  - tiap kode error voucher
  - stok tidak pernah negatif: beberapa goroutine membeli stok terakhir, tepat satu berhasil
  - kuota voucher tidak terlewati secara konkuren
  - pengembalian stok dan voucher tepat sekali (webhook + job bersamaan)
  - batas jumlah refund dan restock, termasuk refund konkuren
  - harga item order = harga varian; `minPrice`/`maxPrice` dan sort harga benar
  - retur: batas waktu (jam disuntik), satu aktif per order, batas jumlah per item, kepemilikan (404), tiap transisi, restock tepat sekali, saran refund pro-rata
  - job kedaluwarsa dengan jam yang disuntik
- Test konkuren dijalankan dengan `-race` dan diulang (`-count=5`) saat verifikasi task.

**Frontend**
- `vitest` untuk `web/shared` (money, apiFetch, cloudinary), logika keranjang, `variants`, `address`, `returnForm`, `variantMatrix`, `voucherForm`, `refundForm`, `userForm`, `slugify`.
- `astro check` untuk `web/store` dan `web/admin`; `astro build` harus sukses.
- `make check-guards` memastikan setiap halaman admin memanggil `guardAdmin`.
- Tidak ada test e2e browser; skenario manual ada di bagian 15.

## 13. Pengaturan akun eksternal (manual, oleh manusia)

**Clerk** (https://dashboard.clerk.com)
1. Buat aplikasi. Salin `Publishable key` dan `Secret key` ke `.env` store, admin dan backend (`CLERK_SECRET_KEY`).
2. *Sessions → Customize session token*: isi claims `{"metadata": "{{user.public_metadata}}", "email": "{{user.primary_email_address}}", "name": "{{user.full_name}}"}`. (Email dan nama dipakai backend untuk snapshot order dan email.)
3. Jadikan akun admin: *Users → pilih user → Public metadata* isi `{"role":"admin"}`.
4. *Webhooks → Add Endpoint*: URL `https://<host-publik>/webhooks/clerk` (lokal: gunakan tunnel ke `localhost:8080`), event `user.created`. Salin *Signing Secret* ke `CLERK_WEBHOOK_SECRET`.
5. Atur URL sign-in/sign-up sesuai `.env.example`.

**Cloudinary** (https://console.cloudinary.com)
1. Catat *Cloud name* (`CLOUDINARY_CLOUD_NAME`, `PUBLIC_CLOUDINARY_CLOUD_NAME`).
2. *Settings → Upload → Upload presets → Add upload preset*: *Signing mode* `Unsigned`, folder `ecommerce`, format yang diizinkan `jpg,png,webp`, batas ukuran file 5 MB. Nama preset ke `PUBLIC_CLOUDINARY_UPLOAD_PRESET`.

**Mailpit:** tidak perlu akun. UI di http://localhost:8025, SMTP di `localhost:1025`.

## 14. Daftar task

Kerjakan berurutan. Centang `[x]` setelah verifikasi task lulus dan commit dibuat.


### Fase 0: Fondasi repo dan docker compose (2 task)

- [x] T01 Fondasi repo: docker compose, Makefile, .gitignore — [T01-repo-foundation.md](tasks/T01-repo-foundation.md)
- [x] T02 Kerangka module Go dan config dari env — [T02-backend-skeleton.md](tasks/T02-backend-skeleton.md)

### Fase 1: Database, migrasi, sqlc, seed (6 task)

- [x] T03 Migrasi katalog dan stok — [T03-migration-catalog.md](tasks/T03-migration-catalog.md)
- [x] T04 Migrasi voucher, order, pembayaran, pengiriman — [T04-migration-commerce.md](tasks/T04-migration-commerce.md)
- [x] T05 Migrasi refund dan retur — [T05-migration-refund-return.md](tasks/T05-migration-refund-return.md)
- [x] T06 Pool pgx, helper WithTx dan helper test database — [T06-db-pool-withtx.md](tasks/T06-db-pool-withtx.md)
- [x] T07 Konfigurasi sqlc — [T07-sqlc-setup.md](tasks/T07-sqlc-setup.md)
- [x] T08 Seed data contoh (`cmd/seed`) — [T08-seed-data.md](tasks/T08-seed-data.md)

### Fase 2: Kerangka HTTP, config, error, auth (3 task)

- [x] T09 Kerangka HTTP: router, error, respons, pagination, health — [T09-http-core.md](tasks/T09-http-core.md)
- [x] T10 Auth Clerk: middleware, 401 dan 403 — [T10-auth-middleware.md](tasks/T10-auth-middleware.md)
- [x] T11 Wiring `cmd/api`: server, migrate, graceful shutdown, check-deps — [T11-api-main.md](tasks/T11-api-main.md)

### Fase 3: Produk, varian dan kategori (6 task)

- [x] T12 Kategori: query, service, endpoint publik dan admin — [T12-categories.md](tasks/T12-categories.md)
- [x] T13 Inti stok: Apply dengan catatan pergerakan — [T13-inventory-ledger.md](tasks/T13-inventory-ledger.md)
- [x] T14 Produk admin: tambah, daftar dan detail — [T14-product-create.md](tasks/T14-product-create.md)
- [x] T15 Produk admin: ubah, hapus, dan CRUD varian — [T15-product-update-variants.md](tasks/T15-product-update-variants.md)
- [x] T16 Produk publik: daftar dan detail — [T16-product-public.md](tasks/T16-product-public.md)
- [x] T17 Validasi keranjang — [T17-cart-validate.md](tasks/T17-cart-validate.md)

### Fase 4: Stok: pergerakan, penyesuaian admin, stok menipis (2 task)

- [x] T18 Stok admin: daftar varian, stok menipis, riwayat — [T18-inventory-admin-read.md](tasks/T18-inventory-admin-read.md)
- [x] T19 Penyesuaian stok manual — [T19-inventory-adjust.md](tasks/T19-inventory-adjust.md)

### Fase 5: Voucher: domain, validasi, CRUD admin (3 task)

- [x] T20 Aturan voucher: validasi dan hitung diskon — [T20-voucher-rules.md](tasks/T20-voucher-rules.md)
- [x] T21 Voucher: klaim, kuota konkuren, cek pelanggan — [T21-voucher-redeem-check.md](tasks/T21-voucher-redeem-check.md)
- [x] T22 Voucher: CRUD admin — [T22-voucher-admin.md](tasks/T22-voucher-admin.md)

### Fase 6: Domain order: transisi status dan perhitungan total (2 task)

- [x] T23 Domain order: transisi status dan total — [T23-order-rules.md](tasks/T23-order-rules.md)
- [x] T24 Pembatalan order tepat sekali (stok dan voucher kembali) — [T24-order-cancel.md](tasks/T24-order-cancel.md)

### Fase 7: Shipping interface dan dummy, cek ongkir (2 task)

- [x] T25 Interface shipping dan provider dummy — [T25-shipping-provider.md](tasks/T25-shipping-provider.md)
- [x] T26 Endpoint cek ongkir — [T26-shipping-rates.md](tasks/T26-shipping-rates.md)

### Fase 8: Payment interface dan dummy, checkout (3 task)

- [x] T27 Interface payment dan provider dummy (termasuk halaman dummy) — [T27-payment-provider.md](tasks/T27-payment-provider.md)
- [x] T28 Checkout: transaksi stok, voucher, order dan pembayaran — [T28-checkout-service.md](tasks/T28-checkout-service.md)
- [x] T29 Endpoint checkout dan kompensasi provider gagal — [T29-checkout-endpoint.md](tasks/T29-checkout-endpoint.md)

### Fase 9: Webhook pembayaran dan pengiriman, job kedaluwarsa, email (5 task)

- [x] T30 Mailer SMTP, fake, dan template email — [T30-mailer.md](tasks/T30-mailer.md)
- [x] T31 Webhook pembayaran (idempotent) — [T31-payment-webhook.md](tasks/T31-payment-webhook.md)
- [x] T32 Job pembatalan order kedaluwarsa — [T32-expiry-job.md](tasks/T32-expiry-job.md)
- [x] T33 Webhook pengiriman (idempotent) — [T33-shipping-webhook.md](tasks/T33-shipping-webhook.md)
- [x] T34 Order milik pelanggan: daftar, detail, status pembayaran — [T34-user-orders.md](tasks/T34-user-orders.md)

### Fase 10: Order admin, pengiriman, statistik (3 task)

- [x] T35 Order admin: daftar dan detail — [T35-admin-orders-read.md](tasks/T35-admin-orders-read.md)
- [x] T36 Admin: buat pengiriman dan simulasi dummy — [T36-admin-shipment.md](tasks/T36-admin-shipment.md)
- [x] T37 Statistik admin: grafik 6 bulan dan ringkasan dashboard — [T37-admin-stats.md](tasks/T37-admin-stats.md)

### Fase 11: Refund (2 task)

- [x] T38 Refund: service dengan dua transaksi, restock, batas jumlah — [T38-refund-core.md](tasks/T38-refund-core.md)
- [x] T39 Endpoint refund admin dan batalkan & refund — [T39-refund-endpoints.md](tasks/T39-refund-endpoints.md)

### Fase 12: Retur (5 task)

- [x] T40 Retur: pengajuan oleh pelanggan — [T40-return-submit.md](tasks/T40-return-submit.md)
- [x] T41 Retur: daftar, detail, batalkan, isi resi pengiriman balik — [T41-return-customer.md](tasks/T41-return-customer.md)
- [x] T42 Retur admin: daftar, detail, setujui, tolak, saran refund — [T42-return-admin-review.md](tasks/T42-return-admin-review.md)
- [x] T43 Retur admin: tandai diterima dengan restock — [T43-return-receive.md](tasks/T43-return-receive.md)
- [x] T44 Retur admin: buat refund dari retur — [T44-return-refund.md](tasks/T44-return-refund.md)

### Fase 13: User admin dan webhook Clerk (2 task)

- [x] T45 Admin: kelola user lewat Clerk Backend API — [T45-admin-users.md](tasks/T45-admin-users.md)
- [x] T46 Webhook Clerk: user.created kirim email selamat datang — [T46-clerk-webhook.md](tasks/T46-clerk-webhook.md)

### Fase 14: web/shared dan kerangka Astro (6 task)

- [x] T47 Workspace pnpm web/ dan paket shared dasar — [T47-web-workspace.md](tasks/T47-web-workspace.md)
- [x] T48 Shared: tipe API, apiFetch, upload Cloudinary — [T48-web-shared.md](tasks/T48-web-shared.md)
- [x] T49 Kerangka Astro store: konfigurasi, Clerk, Svelte, Tailwind — [T49-store-skeleton.md](tasks/T49-store-skeleton.md)
- [x] T50 Store: layout, header, dan helper API — [T50-store-layout.md](tasks/T50-store-layout.md)
- [x] T51 Kerangka Astro admin: konfigurasi dan helper API — [T51-admin-skeleton.md](tasks/T51-admin-skeleton.md)
- [x] T52 Penjaga admin per halaman dan layout admin — [T52-admin-guard.md](tasks/T52-admin-guard.md)

### Fase 15: Store (9 task)

- [x] T53 Store: halaman sign-in dan sign-up — [T53-store-auth.md](tasks/T53-store-auth.md)
- [x] T54 Store: beranda dan daftar produk — [T54-store-catalog.md](tasks/T54-store-catalog.md)
- [x] T55 Store: state keranjang, halaman keranjang, validasi ulang — [T55-store-cart.md](tasks/T55-store-cart.md)
- [x] T56 Store: detail produk dengan pilihan varian — [T56-store-product.md](tasks/T56-store-product.md)
- [x] T57 Store: halaman checkout (alamat, ongkir, voucher, bayar) — [T57-store-checkout.md](tasks/T57-store-checkout.md)
- [x] T58 Store: halaman hasil pembayaran — [T58-store-payment-result.md](tasks/T58-store-payment-result.md)
- [x] T59 Store: riwayat dan detail order — [T59-store-orders.md](tasks/T59-store-orders.md)
- [x] T60 Store: form pengajuan retur dengan foto — [T60-store-return-form.md](tasks/T60-store-return-form.md)
- [x] T61 Store: daftar, detail, batalkan, dan resi retur — [T61-store-returns.md](tasks/T61-store-returns.md)

### Fase 16: Admin (11 task)

- [x] T62 Admin: dashboard dengan grafik — [T62-admin-dashboard.md](tasks/T62-admin-dashboard.md)
- [x] T63 Admin: kelola kategori — [T63-admin-categories.md](tasks/T63-admin-categories.md)
- [x] T64 Admin: daftar produk — [T64-admin-products-list.md](tasks/T64-admin-products-list.md)
- [x] T65 Admin: form produk dengan matriks varian dan upload gambar — [T65-admin-product-form.md](tasks/T65-admin-product-form.md)
- [x] T66 Admin: halaman stok dan penyesuaian — [T66-admin-stock.md](tasks/T66-admin-stock.md)
- [x] T67 Admin: kelola voucher — [T67-admin-vouchers.md](tasks/T67-admin-vouchers.md)
- [x] T68 Admin: daftar dan detail order dengan timeline — [T68-admin-orders.md](tasks/T68-admin-orders.md)
- [x] T69 Admin: buat pengiriman, simulasi, refund, batalkan & refund — [T69-admin-order-actions.md](tasks/T69-admin-order-actions.md)
- [x] T70 Admin: daftar dan detail retur — [T70-admin-returns.md](tasks/T70-admin-returns.md)
- [x] T71 Admin: setujui, tolak, tandai diterima, refund dari retur — [T71-admin-return-actions.md](tasks/T71-admin-return-actions.md)
- [x] T72 Admin: halaman user (daftar, detail, buat, hapus) — [T72-admin-users-pages.md](tasks/T72-admin-users-pages.md)

### Fase 17: Dokumentasi akhir (1 task)

- [x] T73 Dokumentasi akhir: README dan docs/INTEGRATIONS.md — [T73-docs-final.md](tasks/T73-docs-final.md)

### Fase 18: Foto produk dan banner (17 task)

Rencana lengkap: [BANNER_FOTO.md](BANNER_FOTO.md).

- [x] T74 Foto Unsplash untuk tiap warna produk dan kreditnya
- [x] T75 Paket `internal/seed`, `seed_runs`, dan `SEED_ON_START`
- [x] T76 Tabel `banners`, domain, dan endpoint
- [x] T77 Seed banner awal
- [x] T78 Kelola banner di admin
- [x] T79 Store membaca banner dari API
- [x] T80 Dokumentasi dan pemeriksaan akhir
- [x] T81 Galeri 10 foto per produk, kaca pembesar, dan foto layar penuh
- [x] T82 Beranda bercerita saat digulir (GSAP)
- [x] T83 Data contoh 5 produk per kategori, masing-masing 5 foto
- [x] T84 Animasi masuk keranjang
- [x] T85 Footer hidup
- [x] T86 Halaman Masuk dan Daftar
- [x] T87 Pilih metode pembayaran: Midtrans Snap dan halaman simulasi
- [x] T88 Struk belanja setelah pembayaran berhasil, bisa dicetak
- [x] T89 Keranjang kosong hidup dan ikon keranjang
- [x] T90 Navigasi ponsel: bar bawah dan laci kategori

## 15. Definition of Done global

**Perintah yang harus lulus**
- `make up && make migrate && make seed` (dua kali seed tanpa error)
- `make check` (= `lint`, `test`, `check-deps`, `check-guards`, `astro check`)
- `cd backend && go test -p 1 -race -count=3 ./...`
- `pnpm --dir web/store build && pnpm --dir web/admin build`
- `grep -rniE 'cl[a]ude|anthrop[i]c|open[a]i|chatg[p]t|cod[e]x|copil[o]t|gem[i]ni|k[i]ro|co-author[e]d-by|generate[d] (with|by)|\bA[I]\b|ag[e]nt|\bLL[M]\b' README.md docs --exclude-dir=goals` → tanpa hasil

**Daftar periksa**
- [ ] Setiap endpoint di bagian 7 punya test dan dibangun di tepat satu task.
- [ ] `make check-deps` lulus: tidak ada package domain yang mengimpor `internal/payment/dummy` atau `internal/shipping/dummy`.
- [ ] Setiap halaman admin memanggil `guardAdmin` (`make check-guards`).
- [ ] `docs/INTEGRATIONS.md` dan `README.md` ada; `.env.example` ada di `backend`, `web/store`, `web/admin`.
- [ ] Seluruh pesan commit mengikuti Conventional Commits.

**Skenario uji manual** (setelah `make up migrate seed`, `make dev-api dev-store dev-admin`, Clerk dan Cloudinary terisi, satu akun admin)
1. **Belanja dua varian dengan voucher.** Login sebagai pelanggan. Tambahkan produk berharga varian berbeda (misal Kaos Polos `m` Rp99.000 dan `xl` Rp119.000) ke keranjang. Checkout, isi alamat valid, pilih tarif `DUMMY REG`, pakai `HEMAT10`. Periksa total di ringkasan = subtotal − 10% (maks Rp50.000) + ongkir. Bayar di halaman dummy ("Bayar"). Hasil: halaman hasil menampilkan "Pembayaran berhasil", stok kedua varian berkurang di halaman Stok admin (movement `order_reserved`), total order sama dengan ringkasan, email konfirmasi ada di Mailpit.
2. **Pengiriman, refund sebagian dengan restock.** Di admin buka order itu: "Buat pengiriman" → resi `DMY...`; tekan "Simulasikan status berikutnya" dua kali sampai `delivered`. Buat refund sebagian (misal Rp50.000) dengan restock 1 item. Hasil: refund `succeeded`, stok varian itu naik 1 (movement `refund_restock`), payment `partially_refunded`, email refund di Mailpit, timeline lengkap.
3. **Retur.** Pada order lain yang sudah `delivered`: pelanggan buka detail order → "Ajukan retur", pilih item, alasan, deskripsi ≥10 karakter, unggah foto → retur `requested`. Admin buka retur, foto tampil, "Setujui". Pelanggan isi kurir dan resi → `shipped_back`. Admin "Tandai diterima" dengan restock → stok naik (`return_restock`). Admin buat refund dengan jumlah saran → retur `refunded`. Hasil: email di setiap tahap (diajukan, disetujui, diterima, refund), timeline order mencatat semua langkah, stok naik tepat sekali.
4. **Kedaluwarsa.** Checkout order ketiga dengan voucher berkuota dan biarkan tanpa dibayar (atur `PAYMENT_TTL=1m` untuk uji). Setelah job berjalan: order `cancelled`, stok kembali, kuota voucher kembali (`usedCount` turun di admin voucher).
5. **Email.** Semua email di atas terlihat di http://localhost:8025 dan terformat benar (termasuk email selamat datang saat mendaftar akun baru lewat Clerk bila webhook tersambung).

## Log Deviasi

(Bagian 16.)
(Catat setiap penyimpangan dari rencana di sini: tanggal, task, apa yang berbeda, alasannya.)

- T01: port host PostgreSQL 5442 (bukan 5432) — 5432 sudah dipakai container lain di mesin ini; semua contoh URL database memakai `localhost:5442`.
- T01: target `lint` dan `test-api` dilewati jika folder `backend` belum ada — agar `make check` lulus sebelum T02.
- T01: Go tidak terpasang di mesin; toolchain diunduh ke `.tools/go` (di-gitignore) dan dipakai lewat PATH.
- T03: URL database di perintah verifikasi memakai port 5442 (lihat deviasi T01).
- T06: default `TEST_DATABASE_URL` di testutil memakai port 5442 (lihat T01).
- T07: `make sqlc` mengganti header file hasil generate menjadi "Code generated from SQL queries" — agar pemindaian kata kunci sebelum push tetap kosong.
- T09: `DecodeJSON(w, r, dst)` menerima `w` — dibutuhkan `http.MaxBytesReader`.
- T10 (sebelum T12): `NewClerkVerifier(secretKey, authorizedParties, opts...)` kini memeriksa claim `azp` dengan `clerkhttp.AuthorizedPartyMatches` memakai origin dari `CORS_ALLOWED_ORIGINS` — token yang ditandatangani valid tapi dari origin lain ditolak. Token tanpa `azp` tetap lolos (perilaku SDK). `opts` hanya untuk test (JWKSClient); test memakai JWKS palsu lokal.
- T14: query MIN/MAX harga dibungkus COALESCE agar sqlc memberi int64 (bukan nullable); minPrice null ditentukan dari variantCount = 0.
- T15: query GetVariant dan CountVariantsByProductColor tidak dibuat karena tidak ada alur yang membutuhkannya; ditambah LockProduct (SELECT ... FOR UPDATE) agar tambah varian dan ubah produk saling menunggu sehingga gambar warna tidak hilang bersamaan.
- T22: query CountRedemptionsByVoucher tidak dibuat; hapus voucher mengandalkan FK RESTRICT dari voucher_redemptions (409 voucher_in_use) agar atomik tanpa race; usedCount dihitung langsung di ListVouchers/GetVoucherByID. Field isActive opsional (kosong = aktif).
- T14 (perbaikan saat tinjau): CreateProduct mengambil advisory lock transaksi sebelum memilih slug — dua produk bernama sama yang dibuat bersamaan sebelumnya bisa gagal 500 karena slug ganda.
- T26: query GetVariantsByIDs ditambah kolom `p.weight_grams` (kode sqlc di-generate ulang) — endpoint rates menghitung berat dari database tanpa query baru. Hasil `Rates` provider dipetakan apa adanya; error provider dicatat ke log dan client hanya menerima pesan generik 502.
- Fase 7 review: Address.Validate memangkas spasi sebelum menghitung panjang, dan uji batas quantity/jumlah item/variantId ditambah di TestShippingRatesValidation — alamat berisi spasi saja lolos sebelumnya dan batas input belum terlindungi test.
- T27: field `Payment`, `PaymentPages`, `StoreURL` ditambahkan ke `Deps` sekarang (bukan T29) — main.go butuh tempat menyimpan provider agar kompilasi lulus; pemasangan `PaymentPages` di router tetap di T29. Redirect `return` di halaman dummy dicocokkan dengan schema+host StoreURL (bukan awalan string) — awalan string meloloskan `http://localhost:4321.evil.example`.
- T28: `order.Service` mendapat field `Shipping` dan `Origin` (diisi wiring) agar Checkout menghitung ongkir sendiri; `CheckoutInput.PaymentProvider` ditambah untuk kolom `payments.provider`; `CheckoutResult.Items` ditambah untuk daftar barang ke provider; kesalahan input memakai `*order.InputError{Code,Message}` dan kegagalan provider pengiriman `order.ErrShippingProvider`. `testutil/factory.go` tidak diubah karena helper yang ada sudah cukup. Test voucher konkuren memakai varian berbeda per pembeli supaya lock voucher (bukan lock varian) yang diuji; kedua test konkuren sudah diuji mutasi (hapus FOR UPDATE → gagal).
- T29: `APIError` mendapat field `Details any` (tampil sebagai `details`) sehingga literal posisional `&APIError{...}` di httpapi diberi argumen `nil`. `CheckoutInput.ReturnURL` dihapus: URL hasil butuh id order yang baru ada setelah Checkout, jadi handler menyusunnya dan memberikannya ke `StartPayment`. `StartPayment` memakai `context.WithoutCancel` untuk kompensasi agar request yang putus tidak meninggalkan order menggantung. Query `SetPaymentProviderInfo` menyimpan `redirect_url` dan `provider_reference`.
- Fase 8 review: `StartPayment` menyimpan data pembayaran dengan `context.WithoutCancel(ctx)` dan, bila gagal, memanggil `CancelUnpaid(..., "failed", "payment_info_save_failed")` lalu mengembalikan error yang membungkus `ErrPaymentProvider` (502 `payment_provider_error`) — sebelumnya order tetap pending_payment dengan stok dan voucher tertahan dan pelanggan menerima 500.
- Fase 8 review: karakter kontrol (termasuk NUL) ditolak 400 `validation_error` di `shipping.Address.Validate` (semua field teks, `shipping.HasControl`) dan `CheckoutInput.validate` (voucherCode, courier, service); `addressIn.toShipping()` memangkas spasi tepi field teks — NUL menghasilkan 500 (SQLSTATE 22021) dan spasi tepi ikut tersimpan. Baris baru di alamat juga ditolak.
- Fase 8 review: tambah test lock-order (checkout [a,b] dan [b,a] bersamaan dengan CancelUnpaid pada order lain yang memuat kedua varian) dan test kompensasi saat konteks request dibatalkan — urutan `ORDER BY v.id` di `LockVariantsForCheckout` dan `WithoutCancel` di kompensasi sebelumnya tidak dijaga test mana pun.
- Fase 8 review: `config.Load` memangkas `/` di akhir `PUBLIC_BASE_URL`, `STORE_URL`, `ADMIN_URL` — penyambungan path dan origin CORS default menghasilkan `//` atau origin yang tidak cocok.
- Fase 8 review: kolom error baris `/api/checkout` di tabel kontrak API dilengkapi dengan kode yang benar-benar dikembalikan — daftar sebelumnya tidak lengkap.
- Fase 8 review: T31 bagian "Jebakan umum" ditambah aturan webhook mencocokkan `amount` dengan `payments.amount` dan memakai `payment.Rank` — celah yang sama terlihat di tinjauan Fase 8.
- T34: `itemCount` di daftar order adalah jumlah unit (SUM quantity), bukan jumlah baris item. `order.NewService` mengisi `ReturnWindowDays` default 7 dan wiring memakai `RETURN_WINDOW_DAYS`. `returnDeadline` terisi untuk setiap order yang punya `delivered_at`, `returnEligible` hanya jika status `delivered`, belum lewat batas (inklusif) dan tidak ada retur aktif. Detail order dibaca dalam satu transaksi read-only REPEATABLE READ agar konsisten.
- T33: `shipping.Fake` mendapat antrean notifikasi (`Enqueue`); `ParseNotification` mengembalikan `ErrInvalidSignature` saat antrean kosong (sebelumnya mengembalikan notifikasi kosong tanpa error). Notifikasi `failed` setelah `delivered` diabaikan lewat pengecekan eksplisit karena `shipping.Rank(failed)` lebih tinggi dari `delivered`; `failed` lalu `delivered` diabaikan (peringkat lebih rendah).
- T32: `Expirer.RunOnce` mengulang pemilihan batch 50 sampai habis dalam satu panggilan; `main.go` menunggu goroutine job selesai sebelum keluar.
- T31: `Mailer` baru di-wire ke `order.Service` di `main.go` (T30 hanya mengisi `Deps.Mailer`). Webhook pembayaran memakai peringkat status sebagai idempotensi (bukan tabel `webhook_events`, yang khusus webhook Clerk, D8).
- Fase 9 review: `ParsePage` menolak offset di atas 2147483647 dengan 400 `invalid_pagination` — offset besar membuat parameter query Postgres meluap (500) atau terpotong menjadi 0.
- Fase 9 review: email di request webhook dibatasi 3 detik (`mailTimeout`) dan SMTP memakai `DialContext` dengan deadline koneksi, tanpa goroutine pengirim — sebelumnya timeout 10 detik dan goroutine bisa bertahan sampai TCP timeout.
- Fase 9 review: tabel kontrak webhook pembayaran dan pengiriman memuat 400 `invalid_notification` dan 500 — sesuai handler `webhooks_payment.go` dan `webhooks_shipping.go`.
- T31: query UpdatePaymentStatus tidak dibuat, memakai SetPaymentStatusByOrder yang sudah ada — dipakai ulang
- T35: `order.ValidStatus` ditambah untuk memvalidasi filter `status`; `q` yang seluruhnya angka dicocokkan sebagai id persis dan juga ke email (email bisa memuat angka). Detail admin memakai `AdminView` yang menyematkan `View` dan menimpa `payment` (field terluar menang di JSON) — tidak ada struct kedua yang menyalin field.
- T36: `Service.CreateShipment` memakai penjaga per proses (`shipInflight`) agar dua request bersamaan di satu instance hanya memanggil provider sekali; antar-instance, lock order di transaksi 2 tetap menjaga satu shipment (provider bisa terpanggil dua kali, resi yang kalah dicatat di log). `Service.ShipmentOf` ditambah untuk simulate-next; kegagalan simulasi selain `no_next_status` dibalas 502 `shipping_provider_error`. `Deps.ShippingSimulator` diisi main.go lewat type assertion hanya saat `SHIPPING_PROVIDER=dummy`. Uji simulasi dengan provider dummy sungguhan ada di `cmd/api/shipping_wiring_test.go` (paket domain tidak boleh mengimpor dummy).
- T37: `Deps.Clock` ditambah (nil = `time.Now`) untuk statistik; dashboard memakai ulang `ListOrdersAdmin` dan `ListAdminProducts` dengan limit 5, hanya `ListLowStockTop` (limit 10) dan `CountPendingReturns` yang baru. Query grafik memanggil `timezone('UTC', @now)` dan membandingkan `created_at` sebagai timestamptz (bukan `@now::timestamptz AT TIME ZONE` yang salah dibaca sqlc sebagai interval) sehingga batas bulan tidak bergantung zona waktu sesi database.
- Fase 10 review: timeline order pelanggan (`GET /api/orders/{id}`) membuang kunci berawalan `admin` dari `events[].data` (`scrubAdminData`); endpoint admin tetap menampilkan semuanya. Konvensi: data internal admin di `order_events` wajib memakai kunci berawalan `admin` (misalnya `adminUserId`, `adminNote`), supaya tidak bocor ke pelanggan.
- Fase 10 review: parameter teks pencarian (`q`, `search`, `category`) lewat `httpapi.QueryText` yang menolak NUL dan UTF-8 tidak valid dengan 400 `validation_error` (sebelumnya 500, SQLSTATE 22021/22P05). Dipakai di order admin, produk publik dan admin, stok admin.
- Fase 10 review: `simulate-next` membalas 409 `invalid_order_state` jika order tidak berstatus `shipped` (misalnya sudah `refunded`) dan shipment belum `delivered`; shipment `delivered` tetap dijawab 409 `no_next_status`. Sebelumnya notifikasi diabaikan webhook dan respons 200 menyesatkan. `order.Shipment` mendapat field `OrderStatus` (tidak di-encode ke JSON) yang diisi `ShipmentOf`.
- Fase 10 review: `QueryText` membatasi panjang parameter teks pencarian 100 karakter (400 `validation_error` jika lebih) — mencegah pola ILIKE panjang.
- Fase 10 review: indeks `orders(created_at DESC, id DESC)` tidak dibuat — skala kecil, `orders_status_idx` dan `orders_user_idx` sudah ada; tambah bila tabel orders besar.
- T38: `refund.Service` membaca jam dari DB (`now()`), tanpa `Clock`. Hasil provider yang `context.DeadlineExceeded`/`Canceled` dibiarkan `pending` (bukan `failed`) karena hasilnya tidak pasti (D10); panggilan provider dan transaksi 2 memakai `context.WithoutCancel` agar refund yang sudah dicatat tetap selesai bila request putus. Retur yang sudah punya refund `pending`/`succeeded` ditolak `ErrReturnRefundExists`. `CancelAndRefund` dihitung di transaksi 1 yang sama (sisa dan restock dihitung setelah lock order). Pengiriman email best-effort dipindah ke `mail.SendBestEffort` (dipakai `order.sendMail` dan refund).
- T39: `refund.ErrInvalidStatus` ditambah dan `refund.Service.FindByProviderRef(provider, ref)` (provider dicocokkan lewat `payments.provider`); webhook refund yang tidak dikenal dibalas 404 sehingga `TestWebhookRefundKindIgnored` diganti `TestWebhookRefundKindNotTreatedAsPayment`. `Deps.Refunds` ditambah dan di-wire di `main.go`. Id order non-angka di path dibalas 404 (perilaku `pathID` yang sudah ada).
- T40: `returns.NewService(pool, clock, mailer, windowDays, cloud, refunds)` menerima `*refund.Service` (dipakai T44). Validasi URL foto: awalan `https://res.cloudinary.com/<cloud>/`, host persis `res.cloudinary.com`, tanpa userinfo, spasi atau karakter kontrol, maks 500 karakter; cloud kosong menolak semua foto. Pemeriksaan retur aktif dilakukan eksplisit di bawah lock order (409 `return_already_active`), indeks unik tetap pengaman kedua. Batas jumlah per item memakai `quantity` dibeli dikurangi retur non-rejected/non-cancelled (refund tidak ikut dihitung, sesuai rencana). `deskripsi` dipangkas spasi tepinya sebelum dihitung 10–1000 karakter, NUL dan UTF-8 tidak valid ditolak 400.
- T41: query `GetReturnForUpdate` (dari T38) dipakai ulang untuk lock baris retur; kepemilikan dicek setelah lock sehingga retur orang lain tetap 404 sebelum 409. Transisi pelanggan lewat satu fungsi `customerTransition` (CanTransition + UPDATE bersyarat `WHERE status = dari`). Resi pengiriman balik: huruf, angka dan `-` saja; kurir dan resi dipangkas spasi tepinya.
- T42: sisa yang bisa direfund pada detail admin retur dan saran = total − refund succeeded − refund pending (sama dengan `refund.Service`). Body `approve` boleh kosong (catatan opsional); `reject` wajib `note` 3–500 karakter. Event `return_approved`/`return_rejected` menyimpan `adminUserId` (disaring dari timeline pelanggan); catatan admin tampil ke pelanggan hanya lewat `adminNote` di detail retur. Filter `status` daftar retur admin memakai `QueryText` (NUL dan UTF-8 tidak valid → 400).
- T43: `Receive` menghitung sisa restock sebagai dibeli − `restocked_qty` − restock refund `pending` (agar refund pending yang belum selesai tidak membuat `restocked_qty` melewati `quantity` saat difinalisasi). Item tanpa varian (varian dihapus) dengan `restock=true` ditolak `restock_exceeds`. Gagal restock membatalkan seluruh transaksi (status tetap `shipped_back`).
- T44: `returns.Service.RefundReturn` menerjemahkan error modul refund ke error retur (`ErrReturnNotReceived` → 409 `invalid_return_state`, `ErrReturnRefundExists` → 409 `return_refund_exists`, `ErrExceedsRemaining` → 422 `refund_exceeds_remaining`). Body endpoint refund-dari-retur boleh kosong; saran default yang bernilai 0 (tidak ada sisa) dijawab 422 `refund_exceeds_remaining`.
- T45: `auth.RejectedError` ditambah — penolakan Clerk (email atau username sudah dipakai, password lemah) dibalas 400 `user_rejected` dengan pesan Clerk; kegagalan lain dibalas 502 `directory_error` tanpa membocorkan detail. `FakeDirectory` menerima `CreateErr` untuk test. Id user di path hanya `[A-Za-z0-9_]` (maks 100), selain itu 404. Total daftar diambil dari `/users/count` Clerk.
- T46: `Deps.ClerkWebhook` (`*svix.Webhook`, dibuat sekali di `main.go`; nil = rute tidak dipasang) menggantikan secret mentah di Deps. Placeholder `CLERK_WEBHOOK_SECRET` di `.env.example` diganti `whsec_cmVwbGFjZV9tZQ==` karena `svix.NewWebhook` menolak secret yang bukan base64 sehingga API gagal start dengan nilai lama. Event `user.created` tanpa email utama dibalas 200 tanpa email (event tetap tercatat).
- T49: `typescript` di `web/store` dipasang `^5` (5.9) — `@astrojs/check` dan `@astrojs/svelte` menolak TypeScript 7 (peer `<7`), sedangkan `web/shared` tetap TypeScript 7. Versi terpasang: astro 7, `@clerk/astro` 4, svelte 5, tailwind 4. `web/store/.env` lokal (diabaikan git) memakai publishable key palsu agar build dan dev jalan tanpa akun Clerk.
- T50: `@clerk/astro` v4 tidak punya `SignedIn`/`SignedOut`; layout memakai `<Show when="signed-in">` dan `<Show when="signed-out">`. `src/env.d.ts` ditambah untuk tipe `Astro.locals.auth()` dan variabel env.
- T52: `check-guards` dimasukkan ke target `check` di Makefile. Tipe `sessionClaims.metadata.role` lewat `CustomJwtSessionClaims` di `web/admin/src/env.d.ts`. Admin yang belum login dialihkan oleh middleware dan `guardAdmin`; user non-admin ke `/unauthorized` (uji role dengan akun Clerk asli ada di MANUAL_CHECKS.md).
- T53: `.env.example` store sudah memuat `PUBLIC_CLERK_SIGN_IN_URL` dan `PUBLIC_CLERK_SIGN_UP_URL` sejak T49. Lokalisasi Indonesia lewat `@clerk/localizations` (`idID`) di `clerk({ localization })`.
- T55: `CartView` memanggil `/api/cart/validate` lewat `apiFetch` langsung (endpoint publik) agar tidak menunggu pemuatan Clerk. Keranjang disimpan dengan `decodeCart` yang memvalidasi bentuk tiap baris (data rusak → `[]`). Baris yang jumlahnya melebihi stok ditandai "Stok tinggal N" dan memblokir Checkout. Harga dan nama dari server menimpa data lokal.
- T60: `validateReturn` memakai `max` = jumlah dibeli, bukan "dibeli − sudah diretur": `OrderView` tidak memuat jumlah yang sudah diretur, jadi sisa dicek backend (`422 return_quantity_exceeds`, pesan API ditampilkan apa adanya).
- T64: kolom gambar kecil di daftar produk admin dilewati — item `GET /api/admin/products` (kontrak PLAN bagian 7) tidak memuat `images`; menambah field itu berarti mengubah backend di luar lingkup task.
- T66: `/stock/[variantId]` mencari info varian lewat `GET /api/admin/inventory/variants?search=<sku>` (SKU dari query `?sku=` tautan daftar, atau dari riwayat pergerakan) karena tidak ada endpoint detail varian; filter `low=1` memakai endpoint low-stock yang tanpa pencarian dan pagination, jadi pencarian dan pemotongan halaman dilakukan di halaman.
- T69: restock di `validateRefund` dibatasi jumlah dibeli, bukan "dibeli − sudah di-restock": `OrderItem` tidak memuat jumlah yang sudah di-restock, jadi sisa dicek backend (`422 restock_exceeds`, pesan API ditampilkan). Env admin `PUBLIC_SHIPPING_SIMULATION` sudah ada di `.env.example` sejak T51.
- T72: `UserForm` memakai satu field email (bukan "minimal satu"): backend `POST /api/admin/users` mewajibkan `emailAddress` berisi tepat satu email (`400 validation_error` selain itu).
