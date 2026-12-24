# Rencana: siap dibuka, lebih laku, lebih mudah dikelola

Status: **menunggu persetujuan**. Belum ada kode yang diubah.

**Tujuan.** Menambah 13 fitur yang belum ada: 4 syarat sebelum toko dibuka, 6 untuk meningkatkan penjualan, 3 untuk memudahkan admin.

**Pendekatan.** Semua fitur mengikuti pola yang sudah ada: API Go, PostgreSQL, halaman Astro, dan komponen Svelte. Tiap tahap adalah satu branch yang bisa dipakai dan digabung sendiri. Paket baru hanya untuk pemantau error.

**Acuan.** Konvensi di [PLAN.md](PLAN.md) bagian 2 dan 4, skenario tes di [SKENARIO_TES.md](../SKENARIO_TES.md).

---

## 1. Yang perlu Anda putuskan

Kolom "Saran" dipakai kalau Anda tidak memilih lain.

| # | Pertanyaan | Saran | Pilihan lain |
|---|---|---|---|
| K1 | Alamat tersimpan diambil dari mana? | Dari 5 alamat terakhir di pesanan pembeli. Tidak perlu tabel atau halaman baru, dan langsung berguna untuk pembeli lama | Buku alamat dengan label, ubah, dan hapus. Lebih besar, bisa menyusul |
| K2 | Bentuk promo? | Persen per produk dengan tanggal mulai dan selesai. Dipakai untuk harga coret maupun flash sale | Harga promo per varian: lebih bebas, tetapi admin mengisi satu per satu |
| K3 | Voucher boleh dipakai bersama harga promo? | Boleh; voucher dihitung dari harga setelah promo | Tidak boleh: perlu aturan tambahan di voucher |
| K4 | Wishlist dan kabar stok untuk tamu? | Wajib login, karena email diambil dari akun | Tamu mengetik email: perlu verifikasi agar tidak dipakai mengirimi orang lain |
| K5 | Bentuk ekspor? | CSV, satu baris per pesanan, pemisah `;` supaya langsung rapi di Excel berbahasa Indonesia | File `.xlsx`: perlu paket tambahan |
| K6 | Server? | Satu VPS dengan Docker dan Caddy (HTTPS otomatis) | Layanan terkelola: lebih mahal, lebih sedikit yang diurus |
| K7 | Pemantau error? | Sentry, aktif hanya bila `SENTRY_DSN` diisi, tanpa data pribadi pembeli | Cukup log di server: Anda harus rajin memeriksanya |
| K8 | Desain dulu di FigCraft? | Hanya untuk promo dan wishlist, karena paling terlihat pembeli. Sisanya langsung memakai gaya yang ada | Semua didesain dulu, atau tidak sama sekali |

**Data yang hanya Anda punya**

| Data | Dipakai di | Paling lambat |
|---|---|---|
| Nama usaha, alamat, email, nomor WhatsApp, jam layanan | T96, T101, T104 | Sebelum toko dibuka; pengerjaan bisa mulai dengan isian kosong |
| Angka panduan ukuran tiap kategori | T102 | Diisi sendiri lewat admin |
| Domain dan VPS | T110 | Awal tahap 7 |
| Bucket penyimpanan untuk backup | T111 | Awal tahap 7 |
| Akun Sentry | T112 | Awal tahap 7 |

Kunci dan kata sandi diisi langsung oleh Anda di file `.env` server, bukan lewat chat.

---

## 2. Urutan pengerjaan

Ukuran: K = kecil, S = sedang, B = besar.

| Tahap | Task | Isi | Ukuran | Butuh |
|---|---|---|---|---|
| **1. Dasar toko** `feat/dasar-toko` | T96 | Identitas toko dan 4 halaman kebijakan | S | |
| | T97 | SEO dasar | S | T96 |
| | T98 | Pembatas permintaan | S | |
| **2. Cepat terasa** `feat/cepat-terasa` | T99 | Bintang di daftar produk | K | |
| | T100 | Alamat dari pesanan sebelumnya | K | |
| | T101 | Tombol WhatsApp | K | T96 |
| | T102 | Panduan ukuran | S | |
| **3. Kerja admin** `feat/kerja-admin` | T103 | Ekspor pesanan | S | |
| | T104 | Cetak label dan daftar barang | S | T96 |
| **4. Wishlist** `feat/wishlist` | T105 | Wishlist | S | T99 |
| | T106 | Kabar saat stok kembali | S | |
| **5. Promo** `feat/promo` | T107 | Harga promo di server | B | T99 |
| | T108 | Promo di toko dan admin | S | T107 |
| **6. Catatan admin** `feat/catatan-admin` | T109 | Siapa mengubah apa | S | |
| **7. Server** `feat/server` | T110 | Docker dan HTTPS | B | T96, T98 |
| | T111 | Backup dan uji pemulihan | S | T110 |
| | T112 | Pemantau error | S | T110 |

Alasan urutannya:

- Tahap 1 dan 2 kecil, tidak saling mengunci, dan langsung terlihat.
- Promo sesudah wishlist, karena keduanya mengubah query daftar produk yang sama dan promo menyentuh perhitungan uang.
- Server di akhir karena masih tertahan kurir asli (lihat bagian 5). Tahap 7 bisa dimajukan kalau Anda ingin server uji coba.

---

## 3. Aturan untuk semua task

- Uang `BIGINT` rupiah penuh. Harga, stok, ongkir, dan total selalu dihitung ulang di server.
- Stok hanya berubah lewat `inventory.Apply`. Urutan lock tetap: orders, payments/shipments, product_variants (id naik), vouchers.
- Rute baru wajib didaftarkan di `contract_test.go`; query baru ikut diuji di `fault_test.go`.
- Migrasi yang sudah di-commit tidak diubah. Nomor migrasi di rencana ini mengikuti urutan pengerjaan.
- Setelah mengubah `queries/*.sql`: `make sqlc`.
- Halaman admin memanggil `guardAdmin(Astro)` di baris pertama. Teks antarmuka Bahasa Indonesia.
- Komponen diuji dengan `src/test/render.ts`. Tampilan dicek di 390 dan 1440 piksel.
- Tiap task: tes ditulis dulu dan dipastikan gagal, kode dibuat, tes lulus, lalu satu commit. Bagian "Tes" di tiap task menyebut nama tes dan hasil yang diminta.
- Sebelum tahap digabung: `make check`, build store dan admin, `SKENARIO_TES.md`, `PROGRESS.md`, dan `MANUAL_CHECKS.md` diperbarui.

## 4. Kesalahan yang paling mungkin menimpa pengguna

Lima hal ini tidak disebut di daftar permintaan, tetapi punya tesnya sendiri.

| # | Kejadian | Yang seharusnya terjadi | Tes di |
|---|---|---|---|
| 1 | Promo habis saat pembeli masih di halaman checkout | Pembeli diberi tahu harga berubah sebelum membayar. Sekarang server langsung membuat tagihan dengan harga baru; pembeli baru melihatnya di halaman pembayaran | T107, T108 |
| 2 | Semua pembeli terblokir karena permintaan dari server toko terhitung satu alamat IP | Permintaan dari server toko tidak dibatasi per IP | T98 |
| 3 | Nomor telepon `0812…` kehilangan angka nol di Excel, atau nama pembeli berisi rumus | Nol tetap ada, rumus menjadi teks biasa | T103 |
| 4 | Alamat lama muncul setelah pembeli mulai mengetik | Ketikan pembeli tidak tertimpa | T100 |
| 5 | Server uji coba ikut masuk hasil pencarian Google | `robots.txt` menolak semua kecuali di alamat resmi | T97 |

## 5. Tidak termasuk

- **Kurir asli.** Rencana sendiri, dan tetap menjadi penahan utama sebelum toko dibuka: `SHIPPING_PROVIDER` baru mendukung `dummy`.
- Buku alamat lengkap (K1), tombol wishlist di kartu produk, hitung mundur promo, barcode di label. Barcode baru berguna setelah resi asli ada.
- Naskah hukum yang final. Saya menulis draf sesuai cara kerja toko ini; mintalah orang hukum memeriksanya sebelum toko dibuka.

---

## 6. Rincian task

### Tahap 1: dasar toko

#### T96: identitas toko dan halaman kebijakan

**File**
- Buat: `web/shared/src/shop.ts`, `web/shared/src/shop.test.ts`, `web/store/src/layouts/Legal.astro`, `web/store/src/pages/{kebijakan-privasi,syarat,retur-dan-refund,kontak}.astro`
- Ubah: `web/shared/src/index.ts`, `web/store/src/components/{Footer.astro,CheckoutForm.svelte,ProductGallery.svelte,AuthScene.astro}`
- Hapus: `web/store/src/lib/promo.ts` (isinya hanya `RETURN_DAYS`, pindah ke `SHOP.returnDays`)

**Antarmuka**
```ts
export const SHOP: { name: string; legalName: string; address: string; city: string; phone: string; email: string; whatsapp: string; hours: string; returnDays: number };
export const missingShopFields: (shop?: typeof SHOP) => string[]; // nama kolom yang masih kosong
```

**Isi halaman**, sesuai cara kerja sistem sekarang:

| Halaman | Isi wajib |
|---|---|
| Privasi | Data yang disimpan (nama, email, telepon, alamat, pesanan, ulasan dan foto); pihak lain yang menerima data (Clerk untuk login, Midtrans, kurir, Cloudinary untuk foto, Sentry bila aktif); tujuan; cara meminta salinan atau penghapusan |
| Syarat | Harga dan stok, batas bayar 30 menit (`PAYMENT_TTL`), pembatalan otomatis, voucher, aturan ulasan |
| Retur dan refund | Batas `SHOP.returnDays` hari sejak diterima, lima alasan retur, langkah pengajuan, ongkir kirim balik, dan catatan bahwa refund virtual account diproses manual |
| Kontak | Email, WhatsApp, alamat, jam layanan. Kolom kosong tidak ditampilkan |

Footer mendapat kolom "Bantuan". Di bawah tombol Bayar: "Dengan membayar, Anda menyetujui syarat dan kebijakan privasi kami."

**Tes**
- `shop.test.ts`: `missingShopFields({ ...SHOP, email: "" })` memuat `"email"`; `returnDays` = 7.
- `checkout.test.ts`: tautan ke `/syarat` dan `/kebijakan-privasi` ada di ringkasan.

**Selesai jika** keempat alamat membalas 200 dengan satu `<h1>`, dan `grep -rn RETURN_DAYS web` kosong.

**Commit:** `feat(store): halaman kebijakan dan kontak`

#### T97: SEO dasar

**File**
- Buat: `web/store/src/lib/seo.ts`, `web/store/src/lib/seo.test.ts`, `web/store/src/pages/{sitemap.xml,robots.txt}.ts`, `web/store/public/{favicon.svg,og.png}` (1200×630)
- Ubah: `web/store/src/layouts/Layout.astro`, halaman produk, daftar produk, beranda, `.env.example`, `env.d.ts`, `README.md`

**Antarmuka**
```ts
export const clip: (text: string, max?: number) => string;                       // bawaan 160, dipotong di batas kata
export const canonical: (site: string, url: URL) => string;                      // hanya menyimpan ?category dan ?page
export const productJsonLd: (p: ProductDetail, site: string) => string;          // aman ditaruh di <script>
export const sitemapXml: (site: string, paths: string[]) => string;
export const robotsTxt: (site: string) => string;
```
- `Layout` menerima `description?`, `image?`, `noindex?`. Env baru `PUBLIC_SITE_URL`.
- `noindex` untuk keranjang, checkout, pesanan, retur, masuk, daftar, dan hasil pencarian.
- Sitemap memuat halaman statis, kategori, dan semua produk (diambil per 100). API gagal: balas 503, jangan mengirim sitemap yang isinya kurang.

**Tes** (`seo.test.ts`)
- Nama produk `</script><script>` tidak memunculkan `</script>` di hasil `productJsonLd`.
- Produk tanpa ulasan tidak memuat `aggregateRating`; dengan ulasan memuat `ratingValue` dan `reviewCount`.
- `availability` = `OutOfStock` hanya bila semua varian habis.
- `robotsTxt("")` dan `robotsTxt("http://localhost:4321")` berisi `Disallow: /`; `robotsTxt("https://toko.id")` memuat baris `Sitemap:`.
- `sitemapXml` mengubah `&` menjadi `&amp;`.

**Selesai jika** tautan produk yang dibagikan menampilkan judul, deskripsi, dan foto. Diperiksa manual setelah ada alamat publik.

**Commit:** `feat(store): SEO dasar, sitemap, dan robots`

#### T98: pembatas permintaan

**File**
- Buat: `backend/internal/httpapi/ratelimit.go`, `ratelimit_test.go`
- Ubah: `router.go`, `config.go`, `cmd/api/main.go`, `backend/.env.example`, `README.md`

**Temuan.** Router memakai `middleware.RealIP`, yang di chi 5.5 ditandai usang karena alamat IP-nya bisa dipalsukan lewat header. Diganti dengan `middleware.ClientIPFromXFFTrustedProxies`.

**Antarmuka**
```go
type limiter struct{ /* satu jendela waktu; hitungan dikosongkan saat jendela berganti */ }
func newLimiter(limit int, window time.Duration, clock func() time.Time) *limiter
func (l *limiter) allow(key string) (ok bool, retryAfter time.Duration)
func limitBy(l *limiter, key func(*http.Request) string) func(http.Handler) http.Handler // kunci "" = tidak dibatasi
```
- `Deps.RateLimit bool` (tes lain memakai `false`), `Deps.TrustedProxies int` dari env `TRUSTED_PROXIES`, bawaan `0`.
- `TRUSTED_PROXIES=0`: tidak ada batas per IP. Halaman yang disusun server toko memanggil API langsung tanpa header proxy, jadi kuncinya kosong dan tidak terkena batas.
- Ditolak: 429 `rate_limited`, "Terlalu banyak percobaan. Coba lagi dalam N detik.", header `Retry-After`.
- Hitungan disimpan di memori satu proses. Kalau API dijalankan lebih dari satu, pindahkan ke PostgreSQL.

| Rute | Per pengguna | Per IP |
|---|---|---|
| `POST /api/vouchers/check` | 10 per menit | 30 per menit |
| `POST /api/checkout` | 10 per menit | |
| `POST /api/shipping/rates` | 30 per menit | |
| Kirim retur, ulasan, resi balik | 20 per menit, dihitung bersama | |
| `POST /api/cart/validate`, `GET /api/products/{id}/reviews` | | 120 per menit |

**Tes**
- `TestRateLimitVoucher`: permintaan ke-11 dalam semenit 429 dengan `Retry-After` 1–60; pengguna lain tetap 200; jam maju 60 detik, 200 lagi.
- `TestRateLimitIgnoresSpoofedIP`: `TrustedProxies: 1`, header `X-Forwarded-For: <acak>, 1.2.3.4` dengan bagian acak berbeda-beda tetap dihitung satu alamat.
- `TestRateLimitSkipsServerSideCalls`: 200 permintaan ulasan tanpa `X-Forwarded-For` semuanya 200.
- `TestLimiterConcurrent`: 100 goroutine, batas 10, tepat 10 yang lolos (`-race`).

**Commit:** `feat(api): batasi permintaan berulang`

### Tahap 2: cepat terasa

#### T99: bintang di daftar produk

**File:** `queries/products.sql`, `httpapi/products_public.go`, `products_public_test.go`, `web/shared/src/{types,rating}.ts`, `rating.test.ts`, `web/store/src/components/ProductCard.astro`

**Antarmuka:** `ProductSummary.rating: { average: number; count: number }`; `ratingText(r): string` menghasilkan `"4,6 (28)"`, atau `""` bila `count` 0.

Rata-rata dan jumlah diambil dengan subquery ke `product_reviews` yang `hidden_at IS NULL`. Indeks `product_reviews_product_idx` sudah cocok.

**Tes:** `TestPublicListRating`: bintang 5, 4, dan 1 yang disembunyikan menghasilkan `{4.5, 2}`; produk tanpa ulasan `{0, 0}`. Kartu tanpa ulasan tidak menampilkan bintang.

**Commit:** `feat(store): bintang rata-rata di daftar produk`

#### T100: alamat dari pesanan sebelumnya

**File:** `queries/orders.sql` (`ListRecentAddresses`), `httpapi/addresses.go`, `addresses_test.go`, `router.go`, `CheckoutForm.svelte`, `checkout.test.ts`

**Antarmuka:** `GET /api/addresses` (login) membalas `Page<Address>`, paling banyak 5, terbaru dulu, tanpa duplikat. Duplikat = nama, telepon, alamat, dan kode pos sama tanpa membedakan huruf besar. Query-nya memakai `DISTINCT ON` dan sudah diuji bisa diproses sqlc.

**Tampilan:** pilihan "Pakai alamat sebelumnya" di atas formulir. Alamat terbaru terisi otomatis. Semua kolom tetap bisa diubah. Gagal dimuat: formulir kosong seperti sekarang, tanpa pesan error.

**Tes**
- `TestRecentAddresses`: 7 pesanan dengan 6 alamat berbeda menghasilkan 5; dua alamat yang hanya beda huruf besar dihitung satu; pesanan orang lain tidak ikut.
- `checkout.test.ts`: jawaban API datang setelah pembeli mengetik nama, ketikan tetap ada; memilih alamat lain mengosongkan ongkir lama; API gagal, formulir kosong dan bisa dipakai.

**Commit:** `feat(store): isi alamat dari pesanan sebelumnya`

#### T101: tombol WhatsApp

**File:** `web/shared/src/shop.ts`, `shop.test.ts`, buat `web/store/src/components/WhatsAppLink.astro`; dipasang di halaman produk, detail pesanan, footer, dan kontak.

**Antarmuka:** `waLink(text: string, number = SHOP.whatsapp): string`, `""` bila nomor kosong. Komponen tidak menampilkan apa pun bila hasilnya `""`.

Tidak memakai tombol melayang, karena di ponsel akan bertabrakan dengan bar navigasi bawah.

**Tes:** `waLink("Halo & hai", "0812-3456-789")` = `https://wa.me/628123456789?text=Halo%20%26%20hai`; nomor `+62 812…` menghasilkan alamat yang sama; nomor kosong menghasilkan `""`.

**Commit:** `feat(store): tombol tanya lewat WhatsApp`

#### T102: panduan ukuran

**File**
- Buat: migrasi `00007_size_guide.sql`, `web/shared/src/sizeGuide.ts`, `sizeGuide.test.ts`, `web/store/src/components/SizeGuide.svelte`
- Ubah: `queries/categories.sql`, `catalog/category.go`, `httpapi/categories.go`, `products_public.go`, `types.ts`, `CategoryManager.svelte`, `VariantPicker.svelte`

**Skema**
```sql
ALTER TABLE categories ADD COLUMN size_guide TEXT NOT NULL DEFAULT '' CHECK (char_length(size_guide) <= 2000);
```

**Format isian:** satu baris per ukuran, baris pertama judul kolom, dipisah tab atau `;`. Admin cukup menyalin tabel dari Excel. Koma tidak dipakai sebagai pemisah supaya "70,5" aman.

**Antarmuka**
```ts
export const parseSizeGuide: (text: string) => { head: string[]; rows: string[][] } | null; // null = kosong
```
- Server menolak (400) bila jumlah kolom tidak sama di tiap baris, kolom di luar 2–8, atau baris di luar 1–30.
- `PUT /api/admin/categories/{id}`: `sizeGuide` tidak dikirim berarti tetap.
- `ProductDetail.sizeGuide: string` dari kategori produknya.

**Tampilan:** admin punya kotak isian dengan pratinjau tabel. Di toko, tautan "Panduan ukuran" di samping judul Ukuran membuka `<dialog>`; tidak tampil bila kosong.

**Tes:** `TestCategorySizeGuide` (simpan, tidak dikirim berarti tetap, kolom tidak rata 400); `parseSizeGuide("Ukuran\tDada\nM\t100")`; dialog terbuka dan tertutup dengan tombol.

**Commit:** `feat: panduan ukuran per kategori`

### Tahap 3: kerja admin

#### T103: ekspor pesanan

**File**
- Buat: `backend/internal/httpapi/orders_export.go`, `orders_export_test.go`, `web/admin/src/pages/orders/export.csv.ts`
- Ubah: `queries/orders.sql` (`ExportOrders`), `router.go`, `web/admin/src/pages/orders/index.astro`, `web/admin/scripts/check-guards.sh`

**Antarmuka:** `GET /api/admin/orders/export?from=2026-12-01&to=2026-12-31&status=&q=`
- Tanggal memakai WIB dan `to` ikut dihitung. Tanpa tanggal: 30 hari terakhir. Rentang paling panjang 366 hari, paling banyak 10.000 baris; lebih dari itu 400 `too_many_rows` dengan saran memperpendek rentang.
- Isi file: UTF-8 dengan BOM, pemisah `;`, nama `pesanan-2026-12-01-sampai-2026-12-31.csv`.
- Kolom: No. pesanan, Tanggal, Status, Nama, Email, Telepon, Alamat, Kecamatan, Kota, Provinsi, Kode pos, Barang, Subtotal, Diskon, Ongkir, Total, Direfund, Voucher, Kurir, Resi.
- `Barang` berbentuk `Kaos Polos (M, Hitam) x2 | Topi (L, Merah) x1`. Uang angka polos supaya bisa dijumlah.

**Pengaman**
```go
func csvText(s string) string // awali ' bila karakter pertama = + - @ tab atau CR
func csvPhone(s string) string // "081234567890" menjadi "0812-3456-7890", Excel membacanya sebagai teks
```
- Browser tidak bisa menyertakan token di tautan unduhan, jadi file dilewatkan `export.csv.ts` di server admin, yang memeriksa admin sendiri. `check-guards.sh` diperluas ke berkas `.ts` di `src/pages`.

**Tes**
- `TestOrdersExport`: isi, urutan kolom, BOM, saringan status, batas hari WIB (pesanan 23.30 WIB masuk hari itu).
- `TestOrdersExportSafeCells`: nama `=HYPERLINK("x")` diawali `'`; telepon tetap punya angka 0; nama berisi `;` dan tanda kutip tetap satu kolom saat dibaca ulang dengan `encoding/csv`.
- `TestOrdersExportLimits`: `from` sesudah `to`, tanggal salah, dan rentang 367 hari ditolak 400.

**Periksa manual:** buka file di Excel yang Anda pakai. Kalau semua isi masuk ke satu kolom, pemisahnya diganti.

**Commit:** `feat(admin): ekspor pesanan ke CSV`

#### T104: cetak label dan daftar barang

**File:** buat `web/admin/src/pages/orders/print.astro`, `web/admin/src/lib/print.ts`, `print.test.ts`; ubah detail dan daftar pesanan.

**Antarmuka:** `/orders/print?ids=11,12`; `parseIds(q: string | null): number[]` (unik, angka positif, paling banyak 20).

**Isi per pesanan:** satu label 100×150 mm (penerima, telepon, alamat lengkap, kurir dan layanan, nomor resi bila ada, pengirim dari `SHOP`) dan satu halaman daftar barang (foto kecil, nama, ukuran, warna, SKU, jumlah, kotak centang, tanpa harga). Memakai `@page` dan `window.print()` bawaan browser.

**Tombol:** "Cetak label" di detail pesanan yang sudah dibayar, dan "Cetak semua di halaman ini" di daftar saat saringan Dibayar aktif.

**Tes:** `parseIds("3,3,x,-1,4")` = `[3, 4]`; 25 id menjadi 20; `null` menjadi `[]`. Satu pesanan gagal dimuat: disebut nomornya, yang lain tetap tercetak.

**Commit:** `feat(admin): cetak label kirim dan daftar barang`

### Tahap 4: wishlist

#### T105: wishlist

**File**
- Buat: migrasi `00008_wishlist.sql`, `queries/wishlist.sql`, `httpapi/wishlist.go`, `wishlist_test.go`, `web/store/src/components/WishlistButton.svelte`, `web/store/src/pages/wishlist.astro`
- Ubah: `queries/products.sql`, `catalog/product.go`, `router.go`, `Layout.astro`, halaman produk

**Skema**
```sql
CREATE TABLE wishlists (
  user_id    TEXT NOT NULL,
  product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, product_id)
);
```

**Antarmuka** (semua login)

| Rute | Hasil |
|---|---|
| `GET /api/wishlist` | `Page<ProductSummary>`, terbaru disimpan dulu |
| `GET /api/wishlist/{id}` | `{ "saved": true }` |
| `PUT /api/wishlist/{id}` | 204, aman diulang; produk tidak ada 404; lebih dari 200 produk 409 `wishlist_full` |
| `DELETE /api/wishlist/{id}` | 204, aman diulang |

Daftarnya memakai query `ListPublicProducts` dengan saringan tambahan `@user_id`, supaya bintang dan harga promo ikut tanpa query kedua.

**Tampilan:** tombol hati di halaman produk. Tamu diarahkan ke halaman masuk lalu kembali. "Wishlist" masuk ke menu akun (header, footer, dan laci ponsel).

**Tes:** `TestWishlistFlow` (simpan dua kali tetap satu, hapus dua kali tetap 204, milik orang lain tidak terlihat, produk dihapus hilang sendiri); `TestWishlistLimit`; komponen: gagal menyimpan mengembalikan ikon ke keadaan semula dan menampilkan pesan.

**Commit:** `feat: wishlist`

#### T106: kabar saat stok kembali

**File**
- Buat: migrasi `00009_stock_alerts.sql`, `queries/stock_alerts.sql`, `httpapi/stock_alerts.go`, `stock_alerts_test.go`, `jobs/restock.go`, `restock_test.go`
- Ubah: `mail/templates.go`, `cmd/api/main.go`, `VariantPicker.svelte`, `product.test.ts`

**Skema**
```sql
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
```

**Antarmuka**
- `POST /api/stock-alerts` `{ "variantId": 5 }`: 204, aman diulang; stok masih ada 409 `in_stock`; akun tanpa email 400 `email_required`; lebih dari 20 yang menunggu 409 `too_many_alerts`.
- `jobs.Restock{Pool, Mailer, StoreURL, Clock}` dengan `RunOnce(ctx) (int, error)` dan `Start(ctx, interval)`, berjalan tiap menit seperti `Expirer`.
- `mail.BackInStock(to, name, product, size, link string, image string) Message`, memakai `renderOrder`.

Pekerjaan berkala dipilih daripada menyisipkannya di `inventory.Apply`, karena stok bisa kembali dari banyak jalan: penyesuaian, retur, refund, dan pesanan kedaluwarsa. Baris dikunci dengan `SKIP LOCKED`, ditandai `sent_at`, di-commit, baru email dikirim. Artinya email paling banyak terkirim sekali; bila server email mati, kabar itu hilang (sama dengan keputusan D7).

**Perubahan yang perlu diketahui:** ukuran yang habis sekarang tidak bisa diklik sama sekali. Ukuran itu harus bisa dipilih, tetap dicoret, supaya tombol "Kabari saya" punya tempat. Tes `L tidak punya stok sama sekali` di `product.test.ts` ikut diubah.

**Tes**
- `TestStockAlertRules`: keempat jawaban di atas.
- `TestRestockSendsOnce`: stok 0 ke 3, satu email per orang; dijalankan lagi, tidak ada email baru; habis lalu ada lagi tanpa mendaftar ulang, tidak ada email.
- `TestRestockConcurrent`: dua `RunOnce` bersamaan, tiap orang tetap satu email.
- Komponen: varian habis dipilih, tombol "Tambah ke keranjang" berganti "Kabari saya", setelah klik tertulis alamat email tujuannya.

**Commit:** `feat: kabari pembeli saat stok kembali`

### Tahap 5: promo

#### T107: harga promo di server

**File**
- Buat: migrasi `00010_sale.sql`, `backend/internal/order/sale_test.go`
- Ubah: `queries/{products,orders,banners}.sql`, `catalog/product.go`, `order/checkout.go`, `httpapi/{products_public,products_admin,cart,checkout}.go`, `types.ts`

**Skema.** Rumus dan batasnya sudah dicoba di PostgreSQL.
```sql
ALTER TABLE products
  ADD COLUMN sale_percent   SMALLINT CHECK (sale_percent BETWEEN 1 AND 90),
  ADD COLUMN sale_starts_at TIMESTAMPTZ,
  ADD COLUMN sale_ends_at   TIMESTAMPTZ,
  ADD CONSTRAINT products_sale_check CHECK (
    (sale_percent IS NULL AND sale_starts_at IS NULL AND sale_ends_at IS NULL) OR
    (sale_percent IS NOT NULL AND sale_starts_at IS NOT NULL AND sale_ends_at IS NOT NULL AND sale_ends_at > sale_starts_at));

-- +goose StatementBegin
CREATE FUNCTION sale_price(price BIGINT, percent SMALLINT, starts TIMESTAMPTZ, ends TIMESTAMPTZ, at TIMESTAMPTZ)
RETURNS BIGINT LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE WHEN percent IS NOT NULL AND at >= starts AND at < ends
    THEN GREATEST(price * (100 - percent) / 10000 * 100, 1) ELSE price END;
$$;
-- +goose StatementEnd
```
Hasil dibulatkan ke bawah ke Rp100: Rp119.000 dengan promo 20% menjadi Rp95.200.

**Tempat yang wajib memakai `sale_price`.** Terlewat satu saja, harga di layar dan tagihan berbeda.

| Query | Dipakai |
|---|---|
| `LockVariantsForCheckout` | Tagihan |
| `GetVariantsByIDs` | Keranjang, cek voucher, nilai barang untuk ongkir |
| `ListPublicProducts` | Daftar, urut harga, wishlist |
| `ListVariantsByProduct` pada detail publik | Halaman produk |
| Banner dengan produk | Beranda |

Halaman admin tetap menampilkan harga dasar. Waktu `at` selalu dari jam server (`s.Clock()`), bukan `now()` di SQL, supaya bisa dites. `order_items.unit_price` menyimpan harga setelah promo, jadi refund dan retur tidak perlu diubah.

**Antarmuka**
```ts
type Sale = { percent: number; startsAt: string; endsAt: string };
Variant.compareAtPrice: number | null;                              // harga dasar, hanya saat promo aktif
ProductSummary & ProductDetail: sale: { percent: number; endsAt: string } | null; compareAtMin: number | null; compareAtMax: number | null;
```
- `PUT /api/admin/products/{id}`: `sale: Sale | null`; tidak dikirim berarti tetap.
- `GET /api/products?sale=1`: hanya yang sedang promo.
- `POST /api/checkout` menerima `expectedTotal?: number`. Tidak sama dengan hitungan server: 409 `price_changed` dengan `details.total`, dan pesanan tidak dibuat.

**Tes**
- `TestSalePriceEverywhere`: satu produk promo 20%; daftar, detail, keranjang, cek voucher, dan checkout memberi harga yang sama.
- `TestSaleWindow`: sedetik sebelum mulai, tepat mulai, sedetik sebelum selesai, tepat selesai.
- `TestCheckoutPriceChanged`: `expectedTotal` lama setelah promo selesai ditolak 409, stok dan kuota voucher tidak berkurang; tanpa `expectedTotal` tetap jalan.
- `TestSaleWithVoucher`: voucher 10% dihitung dari harga promo.
- `TestSaleRefund`: refund pro-rata pesanan promo tidak melebihi yang dibayar.
- `TestSaleValidation`: persen 0 dan 91, selesai sebelum mulai, dan salah satu tanggal kosong ditolak 400.

**Commit:** `feat(api): harga promo per produk`

#### T108: promo di toko dan admin

**File:** `ProductForm.svelte`, `ProductCard.astro`, `VariantPicker.svelte`, `CartView.svelte`, `CheckoutForm.svelte`, `ProductFilters.astro`, dan tesnya.

**Tampilan**
- Admin: bagian "Promo" di formulir produk berisi persen, mulai, selesai, dan contoh harga setelah promo. Waktu diisi dan ditampilkan dalam WIB.
- Toko: lencana "-20%", harga dasar dicoret (dibacakan "Harga semula" oleh pembaca layar), "Promo sampai 25 Des 2026, 21.00", dan saringan "Promo".
- Checkout mengirim `expectedTotal`. Saat `price_changed`: harga di keranjang diperbarui, total baru tampil, dan pembeli menekan Bayar sekali lagi.

**Tes**
- `checkout.test.ts`: jawaban 409 `price_changed` menampilkan total baru dan tidak pindah halaman; klik Bayar kedua mengirim total baru.
- `catalog.test.ts`: mengosongkan persen mengirim `sale: null`; tidak menyentuh bagian promo berarti `sale` tidak dikirim.
- `product.test.ts`: harga coret hanya tampil bila `compareAtPrice` terisi.

**Commit:** `feat: tampilkan dan atur promo`

### Tahap 6: catatan admin

#### T109: siapa mengubah apa

**File**
- Buat: migrasi `00011_admin_audit.sql`, `queries/audit.sql`, `httpapi/audit.go`, `audit_test.go`, `web/admin/src/pages/audit/index.astro`
- Ubah: `router.go`, `AdminLayout.astro`, `Icon.astro`

**Skema**
```sql
CREATE TABLE admin_audit (
  id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  admin_id    TEXT NOT NULL,
  admin_email TEXT NOT NULL,
  action      TEXT NOT NULL,             -- "PUT /api/admin/products/{id}"
  target      TEXT NOT NULL DEFAULT '',  -- nilai {id}, kosong saat membuat data baru
  payload     JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX admin_audit_created_idx ON admin_audit (created_at DESC);
```

**Cara kerja:** satu middleware di dalam `/api/admin`, setelah `RequireAdmin`. Setiap permintaan selain GET yang berhasil dicatat, jadi rute baru otomatis ikut. Isi yang dikirim admin disimpan, kecuali `password`. Mencatat gagal hanya masuk log dan tidak menggagalkan pekerjaan admin.

**Batasnya:** yang tersimpan adalah isi baru, bukan perbandingan lama dan baru. Penghapusan hanya mencatat nomornya.

**Antarmuka**
```go
func audit(q *gen.Queries) func(http.Handler) http.Handler // dipasang bila Deps.Audit true
var auditLabels = map[string]string{"PUT /api/admin/products/{id}": "Mengubah produk", /* satu per rute */}
```
`GET /api/admin/audit` membalas `Page<{ id, adminEmail, label, target, payload, createdAt }>`.

**Tes**
- `TestAuditLabelsCoverAllRoutes`: setiap rute admin selain GET di `contract_test.go` punya label.
- `TestAuditRecords`: sukses dicatat dengan email admin; 400 dan 404 tidak dicatat; `password` tidak ada di `payload`; isi yang diterima handler tetap utuh.
- `TestAuditFailureDoesNotBlock`: tabel dikunci atau query digagalkan, perubahan produk tetap berhasil.

**Commit:** `feat(admin): catatan perubahan oleh admin`

### Tahap 7: server

#### T110: Docker dan HTTPS

**File**
- Buat: `backend/Dockerfile`, `web/Dockerfile` (`ARG APP=store|admin`), `.dockerignore`, `deploy/{docker-compose.yml,Caddyfile,.env.example}`, `web/shared/scripts/check-shop.ts`, `docs/DEPLOY.md`
- Ubah: `config.go`, `config_test.go`, `web/{store,admin}/astro.config.mjs`, `Makefile` (`check-release`)

**Susunan:** Caddy menerima internet dan meneruskan ke `store:4321`, `admin:4322`, dan `api:8080`. PostgreSQL tidak dibuka ke luar. Migrasi tetap jalan otomatis saat API mulai. `TRUSTED_PROXIES=1`.

**Pengaman konfigurasi:** `APP_ENV=production` menolak mulai bila pembayaran atau pengiriman masih `dummy`, `SEED_ON_START=true`, atau alamat publik bukan `https`. Server uji coba memakai `APP_ENV=staging`. Karena kurir asli belum ada, mode `production` memang belum bisa dinyalakan; itu disengaja.

**Hal yang mudah salah**
- Nilai `PUBLIC_*` dan `API_URL` di Astro tertanam saat build, bukan saat container mulai. Diisi sebagai `ARG`, dan image toko dibuat ulang bila nilainya berubah.
- `.env` tidak boleh masuk image. Diperiksa dengan mencari awalan `sk_` di hasil build.
- Node 26 tidak lagi membawa corepack; pnpm dipasang lewat npm dengan versi yang dikunci.
- Di belakang proxy, Astro perlu `security.allowedDomains`. Cocokkan dengan dokumentasi versi yang terpasang saat mengerjakan.
- API butuh `tzdata` di image untuk tanggal WIB (T103).

**Tes**
- `TestProductionRefusesUnsafeConfig`: keempat syarat di atas, masing-masing menyebut nama env-nya.
- `make check-release`: gagal dan menyebut kolom `SHOP` yang masih kosong.
- `docker compose up` di Mac dengan domain `*.localhost`: ketiga alamat menjawab lewat HTTPS, login Clerk berhasil, dan pembatas per IP mengenali alamat pengunjung.

**Commit:** `feat: jalankan di server dengan Docker`

#### T111: backup dan uji pemulihan

**File:** `deploy/backup/{Dockerfile,backup.sh,restore-check.sh}`, `deploy/docker-compose.yml`, `docs/DEPLOY.md`

- `pg_dump -Fc` tiap 02.00 WIB, 14 hari terakhir disimpan, lalu disalin ke bucket (`BACKUP_REMOTE`). Backup memuat data pembeli, jadi bucket harus privat.
- Berkas ditulis dengan nama sementara lalu diganti namanya, supaya backup yang terputus tidak dikira utuh.
- `BACKUP_PING_URL` dipanggil hanya setelah semuanya berhasil. Layanan pengingat memberi tahu Anda bila panggilan itu tidak datang.
- Foto berada di Cloudinary dan tidak ikut di backup ini.

**Tes:** `restore-check.sh` memulihkan backup terbaru ke database sementara, membandingkan jumlah baris semua tabel, dan keluar dengan kode selain 0 bila berbeda. Dijalankan sekali di Mac dan sekali di server sebelum toko dibuka.

**Commit:** `feat: backup harian dan uji pemulihan`

#### T112: pemantau error

**File:** `backend/internal/report/report.go`, `report_test.go`, `cmd/api/main.go`, `web/{store,admin}/astro.config.mjs`, `.env.example`

**Antarmuka:** `report.Handler(next slog.Handler, send func(msg string, attrs map[string]string)) slog.Handler`. Setiap `slog.Error` yang sudah ada diteruskan ke Sentry, jadi tidak ada pemanggilan baru di kode lain.

- Hanya atribut yang diizinkan yang dikirim: `orderId`, `provider`, `path`, `error`, `panic`, `stack`. Email pembeli yang sekarang tertulis di log email gagal tidak ikut terkirim.
- Teks `error` disaring dari alamat email dan nomor telepon sebelum dikirim.
- Toko dan admin memakai `@sentry/astro` di sisi server saja, supaya halaman tidak bertambah berat.
- `SENTRY_DSN` kosong berarti semuanya mati.
- `/health` didaftarkan ke layanan pemantau dari luar, karena server yang mati tidak bisa melaporkan dirinya.

**Tes:** `TestReportFiltersPersonalData` (atribut `to` hilang, email di teks error menjadi `[email]`); `TestReportOnlyErrors` (Info dan Warn tidak dikirim); pengiriman yang lambat tidak menahan log.

**Commit:** `feat: laporkan error ke pemantau`
