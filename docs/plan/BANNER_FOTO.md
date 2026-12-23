# Rencana: foto produk di seed dan banner yang bisa diubah dari admin

Status: **selesai**. Tambahan saat persetujuan: foto Topi Baseball di database pengembangan ikut diganti dengan foto Unsplash.

## 1. Tujuan

1. Produk contoh memakai foto Unsplash, bukan kotak abu-abu, dan datanya sudah ada saat aplikasi dijalankan atau di-deploy.
2. Foto itu tetap bisa diganti atau diunggah ulang lewat admin, dan tidak pernah ditimpa lagi oleh seed.
3. Semua banner di store tersimpan di database dan bisa diubah dari admin: teks, gambar, tombol, tautan, urutan, tampil atau tidak.

## 2. Kondisi sekarang

| Hal | Kondisi | Akibat |
|---|---|---|
| Foto produk | `backend/cmd/seed/main.go` membuat URL `placehold.co` | Kotak abu-abu |
| Seed ulang | Produk dengan slug yang sudah ada dilewati | Mengganti URL di seed saja **tidak** memperbaiki database yang sudah berisi |
| Aturan gambar | Backend mewajibkan URL `https://`, maksimal 2048 karakter | File lokal tidak bisa dipakai; URL Unsplash bisa |
| Saat API mulai | Migrasi jalan otomatis, seed tidak | Deploy baru berisi toko kosong |
| Catatan T08 | "Seed produksi tidak boleh dijalankan otomatis" | Bertentangan dengan tujuan 1, lihat keputusan B |
| Unggah di admin | Form produk sudah bisa mengunggah ke Cloudinary per warna | Tidak perlu diubah |
| Banner | Teks dan foto tertulis di `web/store/src/pages/index.astro`, `lib/promo.ts`, dan `assets/promo/` | Harus ubah kode untuk ganti promo |

## 3. Keputusan

| # | Keputusan | Alasan | Pilihan lain yang tidak dipakai |
|---|---|---|---|
| A | Foto contoh memakai URL langsung `images.unsplash.com` | Sudah diuji: berfungsi, `https`, ukuran bisa diatur lewat URL, tidak butuh kunci atau unggahan saat deploy | Unggah ke Cloudinary saat seed: butuh kredensial dan jaringan, gagal di CI |
| B | Tambah env `SEED_ON_START`. Bawaan `false`; di `.env.example` diisi `true` | Data langsung ada saat run atau deploy, tetapi toko sungguhan bisa mematikannya | Selalu jalan otomatis: berbahaya untuk toko sungguhan |
| C | Tiap paket seed dicatat dan hanya jalan **sekali** (`seed_runs`) | Produk atau banner yang dihapus admin tidak muncul lagi setiap API dimulai ulang | Cek "tabel kosong": data muncul lagi saat admin menghapus semuanya |
| D | Database lama: foto diganti **hanya** bila masih `placehold.co` | Foto yang sudah diunggah admin aman | Menimpa semua |
| E | Satu tabel `banners` dengan `slot` tetap | Tata letak tetap rapi sesuai desain; admin cukup mengisi | Penyusun halaman bebas: jauh lebih besar dan mudah merusak desain |
| F | Banner bisa ditautkan ke produk (`product_id`) | Harga dan tautan selalu benar dari database; ID produk berbeda di tiap server | Harga diketik manual: cepat usang |
| G | Bar promo dan strip voucher ikut menjadi banner | Semua teks promo ada di satu tempat | Tetap di `promo.ts` |

## 4. Foto produk

Tiap produk butuh satu foto per warna: 12 foto. Enam dari desain, enam dicari saat pengerjaan.

| Produk | Warna | Foto |
|---|---|---|
| Kaos Polos | putih | `fiA7sq2PdnQ` (ada) |
| Kaos Polos | hitam | `0Ylg4YxvXL4` (ada) |
| Kaos Grafis | merah | `tkcGdkDzZk0` |
| Kaos Grafis | biru | `u6276f2dxyg` |
| Celana Chino | cokelat | `11EcYFbVGv0` (ada) |
| Celana Chino | hitam | `ylHcWlrMlzs` |
| Celana Jogger | abu-abu | `D0eeGzigQ2k` (ada) |
| Celana Jogger | hitam | `NXZFzJwE6Sg` |
| Sepatu Sneakers | putih | `jVerIoX3y7c` (ada) |
| Sepatu Sneakers | hitam | `044uX1R-CTs` |
| Topi Baseball | hitam | `hkzMk01QXwU` (ada) |
| Topi Baseball | biru | `MYj5ObRXhCA` |

- Format URL: `https://images.unsplash.com/photo-…?auto=format&fit=crop&w=900&h=1125&q=80` (rasio 4:5, sama dengan kartu produk). Contoh yang diuji berukuran sekitar 88 KB.
- Warna dan jenis barang di foto harus cocok dengan varian, tanpa merek yang menonjol.
- Enam foto baru saya kumpulkan dalam satu lembar untuk Anda lihat.
- Kredit fotografer ditulis di `docs/KREDIT_FOTO.md`.

**Foto Topi Baseball di database Anda** saat ini berisi gambar piksel dari Cloudinary. Sesuai keputusan D, seed tidak mengubahnya. Ganti lewat admin, atau minta saya menggantinya khusus untuk produk itu.

## 5. Database

Migrasi baru `00004_banners.sql`:

```sql
CREATE TABLE seed_runs (
  name   TEXT PRIMARY KEY,
  ran_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE banners (
  id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  slot          TEXT NOT NULL,
  heading       TEXT NOT NULL DEFAULT '',   -- judul bagian, mis. "Wajib punya"
  label         TEXT NOT NULL DEFAULT '',   -- teks kecil atau kode voucher
  title         TEXT NOT NULL DEFAULT '',
  body          TEXT NOT NULL DEFAULT '',
  image_url     TEXT NOT NULL DEFAULT '',
  image2_url    TEXT NOT NULL DEFAULT '',
  image_alt     TEXT NOT NULL DEFAULT '',
  button_label  TEXT NOT NULL DEFAULT '',
  link_url      TEXT NOT NULL DEFAULT '',
  button2_label TEXT NOT NULL DEFAULT '',
  link2_url     TEXT NOT NULL DEFAULT '',
  product_id    BIGINT REFERENCES products(id) ON DELETE SET NULL,
  sort_order    INTEGER NOT NULL DEFAULT 0,
  is_active     BOOLEAN NOT NULL DEFAULT true,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX banners_slot_idx ON banners (slot, sort_order, id);
```

### Daftar slot

"Tampil" adalah jumlah banner aktif teratas yang dipakai store. Sisanya menjadi cadangan.

| Slot | Letak di store | Tampil | Kolom yang dipakai |
|---|---|---|---|
| `announcement` | Bar paling atas, semua halaman | 1 | judul, tautan |
| `info` | Dua kotak di bawah header | 2 | judul, teks |
| `hero` | Banner utama | 1 | judul, teks, 2 gambar, 2 tombol |
| `voucher` | Strip voucher; yang pertama juga di halaman Produk | 3 | judul, teks, label (kode) |
| `highlight` | Wajib punya | 1 | judul bagian, judul, teks, gambar, tombol, produk |
| `discount` | Banner diskon besar | 1 | label, judul ("10%"), teks, gambar, tombol |
| `weekend` | Untuk akhir pekan | 1 | judul bagian, label ("SANTAI"), judul, teks, 2 gambar, tombol, produk |
| `arrival` | Baru masuk | 1 | judul bagian, judul, teks, 2 gambar, tombol |
| `complement` | Pelengkap setelan | 2 | label, judul, gambar, produk |
| `gallery` | Ide setelan (slider) | 6 | gambar, teks alternatif, produk |

Aturan:
- Tautan harus diawali `/` (bukan `//`) atau `https://`. Ini mencegah tautan berbahaya seperti `javascript:`.
- Gambar mengikuti aturan produk: `https://`, maksimal 2048 karakter.
- Bila produk dipilih, tautan dan harga diambil dari produk itu.
- Bila produk dihapus, banner tetap ada tetapi tombolnya hilang sampai diisi ulang.
- Slot tanpa banner aktif tidak ditampilkan. Store tidak error.

## 6. API

| Metode | Rute | Akses | Hasil |
|---|---|---|---|
| GET | `/api/banners` | publik | Banner aktif, urut slot lalu `sort_order` |
| GET | `/api/admin/banners` | admin | Semua banner |
| GET | `/api/admin/banners/{id}` | admin | Satu banner |
| POST | `/api/admin/banners` | admin | Buat |
| PUT | `/api/admin/banners/{id}` | admin | Ubah |
| DELETE | `/api/admin/banners/{id}` | admin | Hapus |

Pola, kode error, dan pemeriksaan 401/403 sama dengan endpoint voucher. Contoh satu item publik:

```json
{
  "id": 5, "slot": "highlight", "heading": "Wajib punya", "label": "", "title": "Kaos Grafis",
  "body": "Sablon tahan cuci", "imageUrl": "https://images.unsplash.com/…", "image2Url": "", "imageAlt": "Kaos putih dengan sablon di punggung",
  "buttonLabel": "Lihat kaos", "linkUrl": "", "button2Label": "", "link2Url": "",
  "product": { "id": 3, "name": "Kaos Grafis", "minPrice": 129000, "maxPrice": 129000, "image": "https://…" }
}
```

## 7. Admin

Menu baru **Banner**, di antara Voucher dan Order.

- **Daftar:** dikelompokkan per slot, dengan gambar kecil, judul, urutan, dan status Tampil, Cadangan, atau Nonaktif. Tersedia Tambah, Ubah, dan Hapus.
- **Form:** hanya menampilkan kolom yang dipakai slot itu, dengan keterangan letaknya di store.
- **Gambar:** unggah ke Cloudinary memakai fungsi yang sudah ada (maksimal 5 MB), atau tempel URL `https://`. Ada pratinjau.
- **Produk:** pilih dari daftar, tanpa mengetik ID.
- **Voucher:** form mengingatkan bahwa teks harus sama dengan voucher aktif. Mengubah teks banner tidak mengubah aturan voucher.

## 8. Store

- Beranda, bar atas, dan kotak voucher di halaman Produk membaca `/api/banners`. Tampilan tetap sama dengan desain Promo.
- Data banner dan kategori diambil sekali per permintaan halaman, bukan dua kali.
- Bila API banner gagal, produk tetap tampil dan banner disembunyikan.
- Fungsi kecil `sizedImage(url, lebar)` meminta ukuran yang sesuai dari Cloudinary dan Unsplash. Tanpa ini, foto 5 MB yang diunggah admin akan dikirim utuh ke ponsel pembeli.
- `lib/promo.ts` tinggal berisi batas hari retur. Sepuluh foto di `assets/promo/` yang pindah ke database dihapus.

## 9. Tahap pengerjaan

| Tahap | Isi | File utama | Selesai bila |
|---|---|---|---|
| 0 | Commit desain Promo yang belum tersimpan, terpisah dari pekerjaan ini | — | `git status` bersih |
| T74 | Cari enam foto, buat lembar foto dan kredit | `docs/KREDIT_FOTO.md` | 12 URL menjawab 200 dan warnanya cocok |
| T75 | Pindahkan seed ke `internal/seed`, foto baru, `seed_runs`, `SEED_ON_START` | `internal/seed/`, `cmd/seed`, `cmd/api`, `internal/config`, migrasi 00004 | Database kosong terisi saat API mulai; foto dari admin tidak berubah |
| T76 | Domain dan API banner | `internal/banner/`, `queries/banners.sql`, `httpapi/banners*.go` | Tes validasi, 401, 403, 404, dan urutan lulus |
| T77 | Seed banner dari isi desain sekarang | `internal/seed/` | Beranda di database baru sama dengan sekarang |
| T78 | Tipe bersama dan halaman admin | `web/shared/src/types.ts`, `web/admin/src/pages/banners/`, `BannerForm.svelte`, `lib/bannerForm.ts` | Tambah, ubah, dan hapus berjalan; `make check-guards` lulus |
| T79 | Store membaca banner | `web/store/src/pages/index.astro`, `Layout.astro`, `lib/banners.ts`, `lib/image.ts` | Tampilan sama; ubah di admin langsung terlihat |
| T80 | Dokumentasi dan pemeriksaan akhir | `README.md`, `PLAN.md`, `PROGRESS.md`, `MANUAL_CHECKS.md` | `make check` dan build lulus |

Setiap tahap menjadi satu commit, jadi mudah ditinjau atau dibatalkan.

## 10. Pengujian

**Otomatis**
- Semua warna varian di seed punya foto `https`.
- Seed dua kali menghasilkan jumlah data yang sama.
- Foto `placehold.co` diganti; foto lain tidak.
- Banner atau produk yang dihapus tidak muncul lagi setelah API dimulai ulang.
- Dua API yang mulai bersamaan tidak membuat data ganda.
- Validasi tiap slot, tautan berbahaya ditolak, banner nonaktif tidak keluar di API publik.
- `sizedImage` untuk Cloudinary, Unsplash, dan URL lain.

**Di browser**
- Beranda dibandingkan sebelum dan sesudah, desktop dan mobile.
- Ubah judul banner di admin, lalu lihat di store.
- Nonaktifkan semua banner: beranda tetap rapi.

**Perlu Anda:** login admin, dan satu kali uji unggah gambar karena filenya masuk ke akun Cloudinary Anda.

## 11. Risiko

| Risiko | Penanganan |
|---|---|
| Foto dihapus pemiliknya di Unsplash, gambar jadi rusak | Hanya untuk data contoh. Toko sungguhan mengunggah foto sendiri lewat admin |
| `SEED_ON_START=true` di toko sungguhan memasukkan produk dan voucher contoh yang bisa dibeli | Bawaan `false`, ditulis jelas di README |
| Teks banner tidak cocok dengan aturan voucher | Peringatan di form. Harga produk selalu otomatis |
| Migrasi di database Anda | Hanya menambah tabel. Data lama tidak diubah, kecuali foto `placehold.co` |

## 12. Di luar rencana ini

- Jadwal tayang banner (mulai dan selesai). Bisa ditambah nanti tanpa mengubah data lama.
- Foto kategori, halaman Masuk dan Daftar, serta Hasil pembayaran. Tetap berupa file di store.
- Teks "Kirim ke seluruh Indonesia", "Lacak resi dari akun", dan "Stok dicek saat checkout".
- Dockerfile atau skrip deploy. Proyek belum punya, dan `SEED_ON_START` bekerja dengan cara deploy apa pun.
