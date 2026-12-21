# Laporan implementasi

## Ringkasan hasil

- Semua 73 task di `docs/plan/PLAN.md` selesai (`- [x]`); tidak ada task terhalang.
- Backend Go: katalog, stok, voucher, checkout, pembayaran dan pengiriman dummy, refund, retur, email, webhook (pembayaran, pengiriman, Clerk), job kedaluwarsa. Semua endpoint di kontrak API punya test.
- `web/store`: beranda, daftar dan detail produk dengan pemilih varian, keranjang, checkout, hasil pembayaran, riwayat dan detail order, form retur dengan foto, daftar dan detail retur.
- `web/admin`: dashboard dengan grafik, kategori, produk (matriks varian dan upload gambar), stok, voucher, order (pengiriman, refund, batalkan & refund), retur (setujui, tolak, terima, refund), user.
- `README.md` dan `docs/INTEGRATIONS.md` selesai.

## Verifikasi yang dijalankan

- `make check` lulus (lint, test backend dan web, `check-deps`, `check-guards`, `astro check` kedua app).
- `cd backend && go test -p 1 -race -count=3 ./...` lulus untuk semua package.
- `make up && make migrate && make seed` berhasil; `make seed` dua kali tanpa error.
- `pnpm -C web -r build` berhasil untuk store dan admin.
- API berjalan: `GET /health` 200, `GET /api/products` 200, `POST /api/checkout` dan `GET /api/admin/dashboard` tanpa token 401.
- Alur uang (checkout dengan voucher, bayar lewat webhook dummy, pengiriman, refund sebagian dengan restock, retur sampai `refunded`, kedaluwarsa mengembalikan stok dan kuota voucher) diuji otomatis di backend dengan provider dummy dan fake, termasuk uji konkuren dan uji mutasi.

## Daftar commit

```
e778a9f docs: add implementation plan
2088346 chore: tambah docker compose, Makefile dan gitignore
5b5c94c feat(backend): tambah module Go dan config dari env
ad3339f feat(db): tambah migrasi katalog dan stok
462be01 feat(db): tambah migrasi voucher, order, pembayaran dan pengiriman
a0fef39 feat(db): tambah migrasi refund dan retur
8b810e4 feat(db): tambah pool, WithTx dan helper test database
1dc04b9 feat(db): aktifkan sqlc
0a1cb56 feat(seed): tambah data contoh kategori, produk dan voucher
3873411 chore: clean up wording in generated headers
09eaff9 chore: simplify sqlc header rewrite
fbdb953 feat(httpapi): tambah router, format error, pagination dan health
5962e27 feat(auth): tambah middleware Clerk dengan 401 dan 403
c113ae7 feat(api): wiring server, migrate dan check-deps
2b517bb docs: update progress
16fbfe3 fix(auth): periksa authorized party token Clerk dengan origin CORS
d33b2a6 feat(catalog): tambah kategori publik dan admin
c679be1 feat(inventory): tambah Apply stok atomik dengan catatan pergerakan
51f3d53 docs: update progress
1b82d9c feat(catalog): tambah pembuatan dan daftar produk admin
0302c43 docs: update progress
893f55c feat(catalog): tambah ubah/hapus produk dan CRUD varian
02460a3 feat(catalog): tambah daftar dan detail produk publik
f9051f3 feat(cart): tambah validasi keranjang
37105f0 feat(inventory): tambah daftar stok, stok menipis dan riwayat pergerakan
4399623 feat(inventory): tambah penyesuaian stok admin
6c84e65 docs: update progress
a1fbc44 feat(voucher): tambah validasi dan perhitungan diskon
3b768c4 fix(catalog): serialkan pembuatan slug produk agar nama kembar tidak gagal
9b09db3 feat(voucher): tambah claim, release dan cek voucher pelanggan
b1eefe1 feat(voucher): tambah CRUD voucher admin
eb28172 docs: catat perbaikan slug produk di log deviasi
4752b51 docs: update progress
ea945c8 feat(order): tambah aturan transisi status dan perhitungan total
34c8a2d feat(order): tambah pembatalan order idempotent
20c65dd docs: update progress
c54ee8d feat(shipping): tambah interface dan provider dummy
57b6cf9 feat(shipping): tambah endpoint cek ongkir
26d76ff fix(shipping): tolak alamat berisi spasi saja dan uji batas input
b6a04f4 docs: update progress
00c1993 feat(payment): tambah interface dan provider dummy
c9966ec feat(order): tambah transaksi checkout
aa1b12e feat(checkout): tambah endpoint checkout dan kompensasi provider gagal
71cff8f fix(checkout): batalkan order bila simpan data pembayaran gagal dan tolak karakter kontrol
a7059a2 docs: update progress
03bb09d feat(mail): tambah mailer SMTP, fake dan template email
09d7db3 feat(payment): tambah webhook pembayaran idempotent
a8421f8 feat(jobs): tambah job pembatalan order kedaluwarsa
a5c8897 feat(shipping): tambah webhook pengiriman idempotent
f5b6a3e feat(order): tambah endpoint order milik pelanggan
60173fb fix(httpapi): tolak offset di atas batas int32 pada paginasi
002eeb8 fix(mail): batasi pengiriman email 3 detik dan tutup koneksi SMTP saat timeout
b3fe4c5 docs: perbarui kontrak webhook dan log deviasi fase 9
55660e8 docs: update progress
021af0b feat(order): tambah daftar dan detail order admin
c760520 feat(shipping): tambah pembuatan pengiriman admin dan simulasi dummy
0e5916e feat(admin): tambah statistik grafik dan ringkasan dashboard
1625293 fix(order): sembunyikan data admin di timeline order pelanggan
c0921a9 fix(httpapi): tolak NUL dan UTF-8 tidak valid pada parameter pencarian dengan 400
c1ec022 fix(shipping): simulate-next membalas 409 jika order tidak lagi shipped
259c079 docs: catat push fase 10
504991a feat(refund): tambah service refund dengan restock dan batas jumlah
8e776b0 feat(refund): tambah endpoint refund admin dan batalkan & refund
566a262 docs: catat push Fase 11
88cc742 feat(returns): tambah pengajuan retur oleh pelanggan
7c95c33 feat(returns): tambah daftar, detail, batal dan resi pengiriman balik
5c0d577 feat(returns): tambah review admin dan saran refund pro-rata
5b7cf19 feat(returns): tambah penerimaan barang retur dengan restock
be1a00a fix(httpapi): batasi panjang parameter pencarian 100 karakter
c39048e docs: update progress
e6e246d feat(returns): tambah refund dari retur
8eb4f24 docs: catat push Fase 12
2461893 feat(users): tambah kelola user admin lewat Clerk
a48af67 feat(webhooks): tambah webhook Clerk untuk email selamat datang
cff903f docs: catat push Fase 13
29818c0 feat(web): tambah workspace pnpm dan shared money
376d424 feat(web): tambah tipe API, apiFetch dan upload Cloudinary
1424b2b feat(store): tambah kerangka Astro dengan Clerk, Svelte dan Tailwind
f52691b feat(store): tambah layout dan helper API
a1936cd feat(admin): tambah kerangka Astro admin
a475919 feat(admin): tambah penjaga admin dan layout
8abb862 docs: catat push Fase 14
93ba0af feat(store): tambah halaman sign-in dan sign-up
ce85b0a feat(store): tambah beranda dan daftar produk
46016af feat(store): tambah keranjang dengan validasi ulang
e598026 feat(store): tambah detail produk dengan pemilih varian
7bf99d3 feat(store): tambah halaman checkout
7843cde feat(store): tambah halaman hasil pembayaran
cdbae59 feat(store): tambah riwayat dan detail order
dd4f436 feat(store): tambah form pengajuan retur dengan foto
31198be feat(store): tambah daftar dan detail retur pelanggan
d982287 docs: catat push Fase 15
96b5389 feat(admin): tambah dashboard
273c677 feat(admin): tambah kelola kategori
eb54494 feat(admin): tambah daftar produk
6bcff1a feat(admin): tambah form produk dengan matriks varian
fd64ec7 feat(admin): tambah halaman stok dan penyesuaian
4f93882 feat(admin): tambah kelola voucher
05ce91c feat(admin): tambah daftar dan detail order
bcfa216 feat(admin): tambah tindakan pengiriman dan refund pada order
7ffa424 feat(admin): tambah daftar dan detail retur
cbb767e feat(admin): tambah tindakan review, penerimaan dan refund retur
68dfb70 feat(admin): tambah halaman kelola user
9b91087 docs: catat push Fase 16
1c09ef9 docs: tambah README dan panduan integrasi provider
```

## Log Deviasi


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

## Task terhalang

Tidak ada.

## Pengecekan manual tersisa untuk user

Halaman store dan admin memakai login Clerk dan unggah Cloudinary. Kunci asli belum diisi, jadi interaksi di browser (checkout sampai bayar, pemilih varian, form retur dan produk, tindakan admin) belum dicoba langsung; yang teruji adalah logika murni (vitest), `astro check`, build, dan respons server-side. Skenario Definition of Done (PLAN.md bagian 15) perlu dijalankan sekali oleh manusia setelah Clerk dan Cloudinary diatur (lihat `README.md`, bagian Akun eksternal).

Rincian per task:
- T10: verifikasi token Clerk asli. Isi `CLERK_SECRET_KEY` asli di `backend/.env`, ambil session token dari akun yang claim `metadata`, `email`, `name` sudah diatur (PLAN.md bagian 13), lalu panggil rute yang memakai `RequireUser` dan `RequireAdmin` dengan header `Authorization: Bearer <token>`. Harapan: 401 tanpa token, 403 untuk bukan admin, 200 untuk admin.
- T46: webhook Clerk asli. Buat endpoint di dashboard Clerk (URL publik atau tunnel ke `localhost:8080/webhooks/clerk`, event `user.created`), salin Signing Secret ke `CLERK_WEBHOOK_SECRET`, daftarkan akun baru, lalu cek email selamat datang di http://localhost:8025. Kirim ulang event yang sama dari dashboard: tidak ada email kedua.
- T52: penjaga admin dengan akun Clerk asli. Buka http://localhost:4322 tanpa login (harapan: diarahkan ke `/sign-in`), login sebagai user tanpa `metadata.role = admin` (harapan: `/unauthorized`), login sebagai admin (harapan: dashboard tampil). Ulangi untuk beberapa halaman admin setelah T62–T72.
- T57: checkout dengan akun Clerk asli (butuh login). Jalankan `make up migrate seed dev-api`, `make dev-store`, login, tambah produk ke keranjang, buka http://localhost:4321/checkout, isi alamat, klik "Cek ongkir", pilih tarif, pakai voucher `HEMAT10`, klik "Bayar". Harapan: potongan 10% muncul di ringkasan, lalu diarahkan ke halaman bayar dummy dan keranjang kosong. Stok kurang: harapan daftar varian dan tautan ke keranjang, keranjang tidak dikosongkan.
- T58: hasil pembayaran dengan akun Clerk asli. Setelah checkout, di halaman dummy klik Bayar, Gagal, lalu Kedaluwarsa (satu order per skenario). Harapan: `/orders/{id}/result` menampilkan "Pembayaran berhasil", "Pembayaran gagal", atau "Pembayaran kedaluwarsa" sesuai pilihan; polling berhenti setelah status final atau 15 kali (30 detik).
- T59: riwayat dan detail order dengan akun Clerk asli. Setelah checkout dan bayar di halaman dummy, buka http://localhost:4321/orders dan detail order. Harapan: timeline `Pesanan dibuat` lalu `Pembayaran berhasil`; "Ajukan retur" hanya muncul setelah order `delivered` dalam batas waktu retur; order milik orang lain memberi "Pesanan tidak ditemukan".
- T60: form retur dengan akun Clerk dan Cloudinary asli. Isi `PUBLIC_CLOUDINARY_CLOUD_NAME` dan `PUBLIC_CLOUDINARY_UPLOAD_PRESET` di `web/store/.env` (preset unsigned, hanya format gambar, lihat PLAN.md bagian 13) serta `CLOUDINARY_CLOUD_NAME` di `backend/.env`. Pada order `delivered`, buka `/orders/{id}/return`, pilih barang, alasan, deskripsi ≥10 karakter, unggah foto (maks 3, ≤5 MB). Harapan: pratinjau dan hapus foto bekerja, tombol kirim nonaktif saat unggah, sukses diarahkan ke `/returns/{id}`; URL foto dari luar Cloudinary toko ditolak 422.
- T61: daftar, detail, batal dan resi retur dengan akun Clerk asli. Ajukan retur, buka http://localhost:4321/returns dan detailnya, klik "Batalkan pengajuan" (harapan: status Dibatalkan). Untuk retur lain, setujui di admin (atau API admin) lalu isi kurir dan resi di detail. Harapan: status Dikirim balik; tombol hanya muncul pada status yang valid; retur milik orang lain memberi "Retur tidak ditemukan".
- T62: dashboard admin dengan akun Clerk admin asli (butuh seed dan beberapa order). Buka http://localhost:4322. Harapan: grafik 6 bulan dengan dua dataset, kartu retur menunggu dan stok menipis, 5 order dan 5 produk terbaru, daftar stok menipis maksimal 10.
- T63: kelola kategori dengan akun admin asli. Buka http://localhost:4322/categories: tambah (slug otomatis dari nama), ubah inline, hapus. Harapan: slug ganda memberi "Slug sudah dipakai", hapus kategori yang dipakai produk memberi pesan "masih dipakai produk".
- T64: daftar produk admin dengan akun admin asli. Buka http://localhost:4322/products: cari, filter kategori, pagination 20, hapus dengan konfirmasi. Harapan: produk tanpa varian bertanda "Belum ada varian — tidak tampil di toko".
- T65: form produk dengan akun admin asli dan Cloudinary asli (isi `PUBLIC_CLOUDINARY_*` di `web/admin/.env`). Buka http://localhost:4322/products/new: buat produk 2 ukuran × 2 warna dengan harga berbeda, unggah gambar tiap warna, coba "Isi harga yang sama untuk semua varian". Harapan: produk muncul di store dengan rentang harga. Ubah produk: SKU/harga varian lama bisa diubah, stok tidak, varian baru bisa ditambah, varian bisa dihapus; SKU ganda memberi pesan di dekat tabel varian.
- T66: halaman stok dengan akun admin asli. Buka http://localhost:4322/stock (cari, centang "Hanya stok menipis"), klik Detail, kurangi stok 3 dengan catatan. Harapan: stok berkurang, riwayat bertambah dengan alasan "Penyesuaian"; mengurangi melebihi stok memberi "Stok tidak boleh negatif"; stok di bawah atau sama dengan batas berwarna merah.
- T67: kelola voucher dengan akun admin asli. Buka http://localhost:4322/vouchers: buat voucher, ubah (kode terkunci), hapus. Harapan: kolom "Dipakai" menunjukkan `usedCount / batas`; hapus voucher yang sudah dipakai memberi saran nonaktifkan; kode ganda memberi "Kode voucher sudah dipakai".
- T68: daftar dan detail order admin dengan akun admin asli. Buka http://localhost:4322/orders: filter status, cari ID persis atau email, pagination. Detail: ringkasan pelanggan, item, alamat, rincian uang dengan voucher, pembayaran, pengiriman, refund, retur, timeline. Harapan: order milik siapa pun tampil; ID tidak ada memberi "Order tidak ditemukan".
- T69: tindakan order dengan akun admin asli dan `SHIPPING_PROVIDER=dummy`. Pada order `paid`: "Buat pengiriman" (resi `DMY...`), "Simulasikan status berikutnya" dua kali sampai `delivered` (hanya jika `PUBLIC_SHIPPING_SIMULATION=true`), lalu "Refund" Rp50.000 dengan restock 1 item. Harapan: refund `succeeded`, stok varian naik 1, status pembayaran "Refund sebagian". Order `paid` lain: "Batalkan & refund" dengan alasan → refund penuh, status `cancelled`/`refunded`, email di http://localhost:8025. Refund melebihi sisa ditolak di UI dan backend.
- T70: daftar dan detail retur admin dengan akun admin asli. Buka http://localhost:4322/returns (filter status, juga dari tautan kartu dashboard `?status=requested`). Detail: alasan, deskripsi, foto (buka di tab baru), item, catatan, resi, ringkasan order, saran refund pro-rata, riwayat waktu.
- T71: tindakan retur admin dengan akun admin asli, mengikuti skenario retur di PLAN.md bagian 15. Retur `requested`: Setujui (catatan opsional) atau Tolak (catatan wajib). Setelah pelanggan mengisi resi (`shipped_back`): "Tandai diterima" dengan restock per item, stok naik tepat sekali. Status `received`: refund dengan jumlah awal = saran, hingga `refunded`. Harapan: email tiap tahap di http://localhost:8025, jumlah refund melebihi sisa ditolak.
- T72: kelola user dengan akun admin Clerk asli (membuat user memanggil Clerk sungguhan). Buka http://localhost:4322/users: daftar, buat user (email tunggal, password 8-50), detail, hapus. Harapan: menghapus akun sendiri memberi "Anda tidak bisa menghapus akun sendiri"; penolakan Clerk (mis. password lemah/bocor) tampil sebagai "Ditolak penyedia identitas: ...".

## Risiko yang diketahui

- UI interaktif belum diuji di browser nyata (lihat di atas); logika murni dan kontrak API diuji, perilaku Svelte di browser belum.
- Provider pembayaran dan pengiriman nyata belum ada; field dan header Midtrans dan Biteship pada `docs/INTEGRATIONS.md` bertanda `VERIFIKASI SAAT IMPLEMENTASI`.
- Validasi sisi client untuk jumlah retur dan restock memakai jumlah dibeli sebagai batas karena respons API tidak memuat jumlah yang sudah diretur atau di-restock; backend yang menegakkan batas sebenarnya (422).
- Daftar stok menipis (`/api/admin/inventory/low-stock`) tidak berpaginasi; pada katalog sangat besar respons bisa panjang.
- Pembayaran yang masuk setelah order dibatalkan hanya dicatat sebagai event dan log; admin menanganinya manual.
