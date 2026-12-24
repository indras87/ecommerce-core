# Memasang di server

Satu VPS Linux dengan Docker. Caddy mengurus HTTPS; hanya port 80 dan 443 yang dibuka. PostgreSQL tidak dibuka ke luar.

## Sebelum mulai

1. Arahkan tiga domain (toko, admin, API) ke alamat IP server.
2. Siapkan akun Clerk, Cloudinary, SMTP, dan (untuk transaksi sungguhan) Midtrans.
3. Isi identitas toko di `web/shared/src/shop.ts`, lalu jalankan `make check-release`.

## Memasang

```bash
cd deploy
cp .env.example .env        # isi semua nilai; jangan commit
cp backup/rclone.conf.example backup/rclone.conf
docker compose --env-file .env up -d --build
```

Migrasi database jalan sendiri saat API mulai. Daftarkan webhook Clerk ke `https://<API_DOMAIN>/webhooks/clerk` dan notifikasi Midtrans ke `https://<API_DOMAIN>/webhooks/payments/midtrans`.

Nilai `PUBLIC_*` tertanam saat build: setelah mengubahnya, jalankan lagi dengan `--build`.

Docker Hub tidak terjangkau dari jaringan Anda? Tambahkan `REGISTRY=mirror.gcr.io/library` di `.env`.

## staging dan production

`APP_ENV=production` menolak mulai bila pembayaran atau kurir masih `dummy`, `SEED_ON_START=true`, atau alamat publik bukan `https`. Kurir asli belum tersedia (`SHIPPING_PROVIDER` baru mendukung `dummy`), jadi untuk sekarang gunakan `staging`.

## Mencoba di komputer sendiri

Pakai domain `toko.localhost`, `admin.localhost`, `api.localhost` (bawaan `.env.example`). Caddy memakai sertifikat lokal, browser akan memperingatkan sekali.

## Backup

Setiap pukul 02.00 WIB, 14 hari terakhir disimpan di volume `backups`, dan disalin ke `BACKUP_REMOTE` bila diisi. Isi `BACKUP_PING_URL` dari layanan pengingat (mis. healthchecks.io) supaya Anda diberi tahu bila backup tidak jalan.

Uji pemulihan sebelum toko dibuka, lalu sesekali:

```bash
docker compose --env-file .env exec backup restore-check.sh
```

Foto ada di Cloudinary dan tidak ikut di backup ini.

## Pemantau error

Isi `SENTRY_DSN` di `.env`. Yang dikirim hanya pesan error dan atribut teknis; email dan nomor telepon disaring. Daftarkan juga `https://<API_DOMAIN>/health` ke layanan pemantau dari luar, karena server yang mati tidak bisa melaporkan dirinya.
