# ecommerce-core

Engine e-commerce headless (API-first) untuk pasar Indonesia. Satu backend Go dengan satu database PostgreSQL, dilengkapi storefront dan dashboard admin berbasis Astro sebagai referensi. Engine ini dirancang menjadi inti beberapa toko: pembayaran dan pengiriman lewat interface, dengan provider `dummy` bawaan untuk pengembangan.

## Arsitektur

| Bagian | Folder | Isi |
|---|---|---|
| Backend | `backend/` | Monolith Go (chi, pgx, sqlc, goose), satu binary HTTP. Domain: katalog, stok, voucher, order, refund, retur. |
| Store | `web/store/` | Storefront Astro (SSR) dengan Svelte 5, Tailwind 4, dan Clerk. |
| Admin | `web/admin/` | Dashboard Astro dengan Svelte 5, Tailwind 4, Clerk, dan chart.js. |
| Shared | `web/shared/` | Tipe JSON API, `apiFetch`, `formatRupiah`, unggah Cloudinary. |
| Database | `docker-compose.yml` | PostgreSQL 17. |
| Email | `docker-compose.yml` | Mailpit (SMTP lokal dengan UI web). |

Aturan penting yang ditegakkan di server: harga, stok, voucher, ongkir, dan total dihitung ulang saat checkout; transisi status order lewat satu aturan (`order.CanTransition`); stok dan kuota voucher dikunci dengan transaksi; webhook diverifikasi tanda tangannya dan idempoten. Rincian lengkap (schema, diagram status, kontrak API, alur) ada di [docs/plan/PLAN.md](docs/plan/PLAN.md).

## Prasyarat

- Go (versi pada `backend/go.mod`)
- Node.js dan pnpm
- Docker dengan Docker Compose
- Akun Clerk dan Cloudinary (gratis) untuk login dan unggah gambar; lihat [Akun eksternal](#akun-eksternal)

## Mulai cepat

```bash
cp backend/.env.example backend/.env
cp web/store/.env.example web/store/.env
cp web/admin/.env.example web/admin/.env
```

Isi kunci Clerk dan Cloudinary di ketiga file `.env` (lihat tabel [environment variable](#environment-variable)). Lalu:

```bash
pnpm --dir web install
```

```bash
make up
```

```bash
make migrate
```

```bash
make seed
```

Jalankan masing-masing di terminal terpisah:

```bash
make dev-api
```

```bash
make dev-store
```

```bash
make dev-admin
```

`make seed` aman diulang (idempotent): 4 kategori, 20 produk (5 per kategori, masing-masing 5 foto Unsplash), 3 voucher (`HEMAT10` dan lainnya), dan 18 banner store. Tiap paket data hanya diisi sekali per database (tercatat di tabel `seed_runs`), jadi data contoh yang dihapus admin tidak muncul lagi. Foto yang sudah diunggah admin tidak ditimpa. Kredit foto: [docs/KREDIT_FOTO.md](docs/KREDIT_FOTO.md).

Data contoh juga bisa diisi otomatis saat API mulai, termasuk saat deploy, dengan `SEED_ON_START=true`. **Biarkan `false` di toko sungguhan**: produk dan voucher contoh bisa dibeli dan dipakai pelanggan.

Banner beranda, bar atas, dan strip voucher diatur di admin, menu **Banner**. Banner hanya teks dan gambar; aturan potongan tetap di menu **Voucher**.

| Layanan | URL |
|---|---|
| API | http://localhost:8080 (cek `GET /health`) |
| Store | http://localhost:4321 |
| Admin | http://localhost:4322 |
| Mailpit (UI) | http://localhost:8025 |
| Mailpit (SMTP) | `localhost:1025` |
| PostgreSQL | `localhost:5442` (5442, bukan 5432, agar tidak bentrok dengan instalasi lokal) |

Dengan provider `dummy`, tombol "Bayar" membuka halaman pembayaran palsu di `http://localhost:8080/dummy/payments/...` yang dilayani backend sendiri. Di admin, pengiriman dummy bisa disimulasikan sampai `delivered`.

## Target Makefile

| Target | Fungsi |
|---|---|
| `make up` / `make down` | Menyalakan / mematikan PostgreSQL dan Mailpit |
| `make migrate` | Menjalankan migrasi database |
| `make seed` | Mengisi data contoh |
| `make sqlc` | Membuat ulang kode query dari SQL |
| `make dev-api` / `dev-store` / `dev-admin` | Menjalankan API, store, admin |
| `make test` | `test-api` (Go) dan `test-web` (vitest) |
| `make lint` | `go vet`, `gofmt`, dan lint web bila ada |
| `make check-deps` | Memastikan hanya `cmd/*` yang mengimpor package provider `dummy` |
| `make check-guards` | Memastikan setiap halaman admin memanggil `guardAdmin` |
| `make check-web` | `astro check` dan `tsc` untuk semua paket web |
| `make check` | Semuanya di atas: `lint`, `test`, `check-deps`, `check-guards`, `check-web` |

Test backend memakai database terpisah (`TEST_DATABASE_URL`, nama harus berakhiran `_test`) dan dijalankan berurutan (`go test -p 1`). Setelah `make up`, buat database test sekali bila belum ada (skrip `docker/initdb` membuatnya otomatis pada volume baru).

## Fitur

- Beranda bercerita saat digulir (GSAP), isinya dari banner dan produk di database.
- Katalog: kategori, produk, varian ukuran × warna dengan harga dan stok sendiri, gambar per warna dan galeri sampai 10 foto (Cloudinary), dengan kaca pembesar dan foto layar penuh di halaman detail.
- Stok dengan buku besar `inventory_movements` dan penyesuaian manual admin; daftar stok menipis.
- Voucher persen, nominal, dan gratis ongkir dengan kuota total dan per pengguna.
- Checkout: alamat Indonesia, tarif ongkir, voucher, dan pembayaran; kedaluwarsa otomatis mengembalikan stok dan kuota voucher.
- Pembayaran dan pengiriman lewat interface provider (bawaan: `dummy`), dengan webhook bertanda tangan.
- Refund sebagian atau penuh dengan restock opsional, pembatalan & refund.
- Retur oleh pelanggan (foto, resi pengiriman balik), review admin, penerimaan dengan restock, refund pro-rata.
- Ulasan pembeli per barang setelah pesanan diterima (bintang, cerita, foto), dengan email ajakan; admin membalas atau menyembunyikan.
- Email transaksional lewat SMTP (pembayaran, pengiriman dengan nomor resi, refund, retur, ajakan ulasan); webhook Clerk untuk email selamat datang.
- Dashboard admin: grafik order 6 bulan, order dan produk, stok, voucher, retur, user.

**Di luar lingkup:** adapter Midtrans, Xendit, Biteship, atau RajaOngkir (hanya panduan di [docs/INTEGRATIONS.md](docs/INTEGRATIONS.md)); label pengiriman retur otomatis; multi-gudang, multi-mata-uang, dan multi-toko; test e2e browser; penanganan otomatis pembayaran yang masuk setelah order dibatalkan (dicatat sebagai event, admin menanganinya manual).

Memasang di server: [docs/DEPLOY.md](docs/DEPLOY.md).

## Akun eksternal

**Clerk** ([dashboard](https://dashboard.clerk.com))
1. Buat aplikasi. Salin Publishable key dan Secret key ke `.env` store, admin, dan backend (`CLERK_SECRET_KEY`).
2. Sessions → Customize session token, isi claims `{"metadata": "{{user.public_metadata}}", "email": "{{user.primary_email_address}}", "name": "{{user.full_name}}"}`. Backend memakai email dan nama untuk snapshot order dan email.
3. Jadikan akun admin: Users → pilih user → Public metadata, isi `{"role":"admin"}`.
4. Webhooks → Add Endpoint: URL `https://<host-publik>/webhooks/clerk` (lokal: tunnel ke `localhost:8080`), event `user.created`. Salin Signing Secret ke `CLERK_WEBHOOK_SECRET`.

**Cloudinary** ([console](https://console.cloudinary.com))
1. Catat Cloud name (`CLOUDINARY_CLOUD_NAME`, `PUBLIC_CLOUDINARY_CLOUD_NAME`).
2. Settings → Upload → Upload presets: Signing mode `Unsigned`, folder `ecommerce`, format `jpg,png,webp`, batas ukuran 5 MB. Nama preset ke `PUBLIC_CLOUDINARY_UPLOAD_PRESET`. Jangan menaruh API secret di frontend.

## Environment variable

Semua nilai contoh ada di `.env.example` masing-masing folder.

### Backend (`backend/.env`)

| Nama | Wajib | Contoh | Kegunaan |
|---|---|---|---|
| `APP_ENV` | opsional | `development` | label lingkungan untuk log |
| `HTTP_ADDR` | opsional | `:8080` | alamat listen |
| `DATABASE_URL` | wajib | `postgres://ecommerce:ecommerce@localhost:5442/ecommerce?sslmode=disable` | koneksi PostgreSQL |
| `TEST_DATABASE_URL` | hanya test | `postgres://ecommerce:ecommerce@localhost:5442/ecommerce_test?sslmode=disable` | database test (nama berakhiran `_test`) |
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
| `PAYMENT_PROVIDER` | opsional | `dummy` | `dummy` (halaman simulasi) atau `midtrans` (Midtrans Snap) |
| `MIDTRANS_SERVER_KEY` | wajib jika provider midtrans | (kosong) | server key dari dashboard Midtrans, Settings > Access Keys |
| `MIDTRANS_PRODUCTION` | opsional | `false` | `true` untuk transaksi sungguhan; kuncinya harus kunci produksi |
| `SHIPPING_PROVIDER` | opsional | `dummy` | provider pengiriman (default `dummy`) |
| `DUMMY_PAYMENT_SECRET` | wajib jika provider dummy | `dev-payment-secret` | kunci HMAC webhook dummy pembayaran |
| `DUMMY_SHIPPING_SECRET` | wajib jika provider dummy | `dev-shipping-secret` | kunci HMAC webhook dummy pengiriman |
| `PAYMENT_TTL` | opsional | `30m` | umur pembayaran sebelum kedaluwarsa |
| `STORE_ORIGIN_CITY` | wajib | `Bandung` | kota asal pengiriman |
| `STORE_ORIGIN_POSTAL_CODE` | wajib | `40111` | kode pos asal |
| `LOW_STOCK_THRESHOLD` | opsional | `5` | batas stok menipis |
| `RETURN_WINDOW_DAYS` | opsional | `7` | batas hari pengajuan retur |
| `TRUSTED_PROXIES` | opsional | `0` | jumlah proxy di depan API; dipakai pembatas permintaan per alamat IP |
| `SEED_ON_START` | opsional | `false` | isi data contoh sekali saat API mulai; jangan `true` di toko sungguhan |
| `CLOUDINARY_CLOUD_NAME` | wajib | `demo` | validasi URL foto retur dan ulasan |

### Store (`web/store/.env`)

| Nama | Wajib | Contoh | Kegunaan |
|---|---|---|---|
| `PUBLIC_CLERK_PUBLISHABLE_KEY` | wajib | `pk_test_...` | Clerk di browser |
| `CLERK_SECRET_KEY` | wajib | `sk_test_...` | Clerk di server Astro |
| `PUBLIC_CLERK_SIGN_IN_URL` | opsional | `/sign-in` | halaman masuk |
| `PUBLIC_CLERK_SIGN_UP_URL` | opsional | `/sign-up` | halaman daftar |
| `API_URL` | wajib | `http://localhost:8080` | URL backend dari server Astro |
| `PUBLIC_API_URL` | wajib | `http://localhost:8080` | URL backend dari browser |
| `PUBLIC_CLOUDINARY_CLOUD_NAME` | wajib | `demo` | unggah foto retur dan ulasan |
| `PUBLIC_CLOUDINARY_UPLOAD_PRESET` | wajib | `ecommerce_unsigned` | preset unsigned |
| `PUBLIC_CLOUDINARY_API_HOST` | opsional | `api-ap.cloudinary.com` | alamat unggah wilayah lain; kosong = `api.cloudinary.com` |
| `PUBLIC_SITE_URL` | wajib di server resmi | `https://toko.id` | alamat publik untuk canonical, gambar berbagi, sitemap, dan robots; kosong = tidak diindeks |

### Admin (`web/admin/.env`)

| Nama | Wajib | Contoh | Kegunaan |
|---|---|---|---|
| `PUBLIC_CLERK_PUBLISHABLE_KEY` | wajib | `pk_test_...` | Clerk di browser |
| `CLERK_SECRET_KEY` | wajib | `sk_test_...` | Clerk di server Astro |
| `PUBLIC_CLERK_SIGN_IN_URL` | opsional | `/sign-in` | halaman masuk |
| `API_URL` | wajib | `http://localhost:8080` | URL backend dari server Astro |
| `PUBLIC_API_URL` | wajib | `http://localhost:8080` | URL backend dari browser |
| `PUBLIC_CLOUDINARY_CLOUD_NAME` | wajib | `demo` | unggah gambar produk |
| `PUBLIC_CLOUDINARY_UPLOAD_PRESET` | wajib | `ecommerce_unsigned` | preset unsigned |
| `PUBLIC_CLOUDINARY_API_HOST` | opsional | `api-ap.cloudinary.com` | alamat unggah wilayah lain; kosong = `api.cloudinary.com` |
| `PUBLIC_SHIPPING_SIMULATION` | opsional | `true` | tombol simulasi pengiriman (hanya jika backend memakai provider dummy) |

## Keamanan

- Secret hanya dari environment; `.env` tidak ikut git, hanya `.env.example` dengan nilai contoh.
- Webhook pembayaran, pengiriman, dan Clerk diverifikasi tanda tangannya (HMAC atau Svix) dan idempoten; jumlah pembayaran dicocokkan dengan data order.
- Otorisasi ditegakkan di backend pada setiap endpoint (401 tanpa token, 403 bukan admin). `guardAdmin` di halaman admin hanya untuk pengalaman pengguna.
- Harga, ongkir, diskon, dan total tidak pernah dipercaya dari client.

## Dokumentasi

- [docs/plan/PLAN.md](docs/plan/PLAN.md): keputusan, schema, diagram status, kontrak API, alur penting, strategi test.
- [docs/INTEGRATIONS.md](docs/INTEGRATIONS.md): cara menambah adapter pembayaran dan pengiriman nyata (Midtrans, Biteship).
- [docs/plan/MANUAL_CHECKS.md](docs/plan/MANUAL_CHECKS.md): pengecekan manual yang butuh akun Clerk atau Cloudinary asli.
