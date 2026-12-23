# Progress

Tool: go1.27.5 (diunduh ke `.tools/go`, diabaikan git; PATH=.tools/go/bin), node v26.10.0, pnpm 12.23.0, docker compose v5.8.0.
Remote: https://github.com/indras87/ecommerce-core

T01 | selesai | compose (postgres:5442, mailpit), Makefile, .gitignore, README | docker compose config -q; make up; psql ecommerce_test select 1; make check
T02 | selesai | module Go, tool sqlc+goose, config dari env dengan test | go test ./internal/config/...; go build ./...; go tool sqlc version; go tool goose -version
Fase 0 | pushed | 5b5c94c
T03 | selesai | migrasi katalog+stok, db.Migrate embed | goose up/down/up; psql \d product_variants; go build ./...
T04 | selesai | migrasi voucher, order, pembayaran, pengiriman | goose up/down/up; psql \d orders, \d voucher_redemptions
T05 | selesai | migrasi refund dan retur, unique index retur aktif | goose up/down/up; insert retur aktif ganda ditolak unique_violation
T06 | selesai | pool pgx, WithTx, testutil.NewDB dengan guard _test | go test -p 1 ./internal/db/...
T07 | selesai | sqlc.yaml, query Ping, kode gen ter-commit | make sqlc; go test -p 1 ./internal/db/... (TestPing)
T08 | selesai | cmd/seed idempotent: 4 kategori, 6 produk, 3 voucher | make seed (2x); go test -p 1 ./cmd/seed/...
Fase 1 | pushed | 09eaff9
T09 | selesai | router chi, format error, pagination, health, CORS, recoverer | go test -p 1 ./internal/httpapi/...
T10 | selesai | Principal, Verifier (Clerk + Fake), RequireUser/RequireAdmin 401/403 | go test -p 1 ./internal/auth/... ./internal/httpapi/...
T11 | selesai | cmd/api wiring, subcommand migrate, graceful shutdown, check-deps | make migrate; make check-deps; curl /health 200; make check
Fase 2 | pushed | c113ae7
T12 | selesai | kategori: query sqlc, catalog service, 4 endpoint dengan 401/403/409 | go test -p 1 ./internal/catalog/... ./internal/httpapi/...; make check
T13 | selesai | inventory.Apply/ApplyAll atomik dengan movement, factory MakeProduct/MakeVariant | go test -p 1 -race ./internal/inventory/...; go test -count=5 -run Concurrent; make check
T12-T13 | pushed | c679be1
T14 | selesai | produk admin: buat dengan varian dan stok awal, daftar, detail; slug unik; kode 400/409/422 | go test -p 1 ./internal/catalog/... ./internal/httpapi/... (lulus)
T15 | selesai | ubah/hapus produk, tambah/ubah/hapus varian; lock produk saat tambah dan ubah; snapshot order terjaga | go test -p 1 ./internal/catalog/... ./internal/httpapi/... (lulus)
T16 | selesai | daftar dan detail produk publik: filter, cari (escape %/_), sort, pagination, minPrice/maxPrice dari agregat | go test -p 1 ./internal/httpapi/... (lulus)
T17 | selesai | POST /api/cart/validate: harga dan stok dari database, urutan dipertahankan, batas 50 item dan quantity 1-20 | go test -p 1 -run CartValidate ./internal/httpapi/... (lulus)
T18 | selesai | GET stok admin: varian (cari nama/SKU), stok menipis (batas inklusif dari LOW_STOCK_THRESHOLD), riwayat movement dengan filter variantId | go test -p 1 -run "LowStock|Movements|InventoryRead" ./internal/httpapi/ (lulus)
Fase 3 | pushed | f9051f3
T19 | selesai | POST penyesuaian stok admin: delta dan catatan tervalidasi, lewat inventory.Apply, 409 insufficient_stock, adminUserId tercatat | go test -p 1 -race ./internal/inventory/... ./internal/httpapi/... (lulus)
Fase 4 | pushed | 4399623
T20 | selesai | paket voucher tanpa DB: Validate dengan tujuh kode error berurutan, Compute persen/nominal/gratis ongkir tanpa overflow, NormalizeCode | go test -count=1 ./internal/voucher/... (lulus); make check (lulus)
T21 | selesai | voucher: Claim (FOR UPDATE), Record, Release, Preview; POST /api/vouchers/check dengan 401 dan 422 voucher_*; factory MakeVoucher dan MakeOrderRow | go test -p 1 -race ./internal/voucher/... ./internal/httpapi/...; go test -p 1 -count=5 -run Concurrent ./internal/voucher/ (lulus)
T22 | selesai | CRUD voucher admin: validasi tipe/nilai/batas, kode unik 409 code_taken, usedCount aktif, hapus terpakai 409 voucher_in_use | go test -p 1 -race ./internal/httpapi/... ./internal/voucher/... (lulus)
Fase 5 | pushed | eb28172
T23 | selesai | order: CanTransition/Transition satu-satunya aturan transisi, ComputeTotals, konstanta dan AddEvent | go test ./internal/order/... (lulus); make sqlc
T24 | selesai | order.Service.CancelUnpaid + cancelInTx: cek status setelah FOR UPDATE, stok dan voucher kembali tepat sekali, varian terhapus aman; factory MakeOrderWithItems | go test -p 1 -race ./internal/order/...; go test -count=5 -race -run Concurrent ./internal/order/ (lulus); make check
Fase 6 | pushed | 34c8a2d
T25 | selesai | interface shipping (Rank, Address.Validate) dan provider dummy: tarif per kg dibulatkan ke atas, resi DMY+10 digit, webhook HMAC dengan hmac.Equal, SimulateNext | go test ./internal/shipping/... (lulus); make check-deps (lulus)
T26 | selesai | POST /api/shipping/rates: alamat divalidasi, berat dari DB dengan varian ganda dijumlahkan, 400 variant_not_found, 502 shipping_provider_error; Deps.Shipping/StoreOrigin, provider dipilih di main.go; shipping.Fake | go test -p 1 ./internal/httpapi/... (lulus); make check-deps (lulus)
Fase 7 | pushed | 26d76ff
T27 | selesai | interface payment (Rank, ErrInvalidSignature), payment.Fake, provider dummy: HMAC, halaman bayar, notify bertanda tangan, redirect hanya ke host StoreURL, refund langsung succeeded | go test ./internal/payment/... (lulus); make check-deps (lulus)
T28 | selesai | order.Service.Checkout: lock varian id naik lalu voucher, harga dan ongkir dihitung server, OutOfStockError memuat semua varian kurang, rollback penuh; kuota voucher dan stok terakhir lulus uji konkuren dan uji mutasi | go test -p 1 -race ./internal/order/...; go test -p 1 -count=5 -race -run Concurrent ./internal/order/ (lulus); make check-deps
T29 | selesai | POST /api/checkout: pemetaan error (409 out_of_stock dengan details, 422 voucher_*, 400, 502), StartPayment dengan kompensasi CancelUnpaid, PaymentPages dipasang di /dummy/payments, Deps.Orders di-wire di main.go | go test -p 1 -race ./internal/order/... ./internal/httpapi/... (lulus); make check-deps; make check (lulus)
Fase 8 | pushed | 71cff8f
T30 | selesai | paket mail: interface Mailer, SMTP (subjek terkode, alamat divalidasi, hormati ctx), Fake aman konkuren, 8 template html/template; Deps.Mailer di-wire di main.go | go test -race ./internal/mail/...; go build ./...; make check-deps
T31 | selesai | webhook pembayaran: ApplyPayment (lock order lalu payment, cek amount, Rank, payment_after_cancel, email sekali), POST /webhooks/payments/{provider}; Mailer di-wire ke order.Service | go test -p 1 -race ./internal/order/... ./internal/httpapi/...; uji mutasi lock (gagal tanpa FOR UPDATE); make check-deps
T32 | selesai | jobs.Expirer: RunOnce menguras batch 50 dengan SKIP LOCKED lalu CancelUnpaid idempotent, Start dengan ticker 1 menit berhenti saat ctx batal; main.go menunggu job saat shutdown | go test -p 1 -race ./internal/jobs/...; uji mutasi (tanpa FOR UPDATE: total 19/12, stok 14); make check-deps
T33 | selesai | ApplyShipping (lock order lalu shipment, Rank, delivered_at sekali, failed tidak menyentuh order, order bukan shipped diabaikan) dan POST /webhooks/shipping/{provider}; shipping.Fake mendapat antrean notifikasi | go test -p 1 -race ./internal/order/... ./internal/httpapi/...; uji mutasi lock (gagal: applied 8); make check-deps
T34 | selesai | GET /api/orders, /api/orders/{id}, /api/orders/{id}/payment dengan filter user di SQL (404 untuk milik orang lain), order.View dengan timeline, returnEligible/returnDeadline, redirectUrl hanya saat pending | go test -p 1 -race ./internal/order/... ./internal/httpapi/...; uji mutasi (hapus filter user dan ubah batas → test gagal); make check
Fase 9 | pushed | b3fe4c5
T35 | selesai | GET /api/admin/orders (filter status, q id persis atau email ILIKE ter-escape) dan /api/admin/orders/{id} (View + data pelanggan, refundableAmount, provider/referensi payment) | go test -p 1 ./internal/httpapi/... ./internal/order/... (lulus); make check-deps
T36 | selesai | POST /api/admin/orders/{id}/shipment (lock order, panggil provider di luar transaksi, cek ulang di transaksi kedua, satu shipment per order) dan simulate-next hanya jika Deps.ShippingSimulator ada; uji dummy end-to-end di cmd/api | go test -p 1 -race ./internal/order/... ./internal/httpapi/... ./cmd/...; uji mutasi (tanpa lock, tanpa cek status, tanpa penjaga → gagal); make check-deps
T37 | selesai | GET /api/admin/stats/orders-chart (6 bulan UTC, bulan kosong 0, jam disuntik) dan /api/admin/dashboard (5 order, 5 produk, stok menipis maks 10, pendingReturns = requested/shipped_back/received) | go test -p 1 ./internal/httpapi/... (lulus, juga dengan PGTZ=Asia/Jakarta); uji mutasi (zona sesi, status approved dihitung → gagal); make check-deps
Fase 10 | pushed | c1ec022
T38 | selesai | refund.Service: dua transaksi, sisa dihitung dari succeeded+pending, restock hanya saat succeeded, Finalize idempotent, dukungan retur; mail.SendBestEffort | go test -p 1 -race ./internal/refund/...; -count=5 -run Concurrent; uji mutasi (tanpa FOR UPDATE order → gagal); check-deps
T39 | selesai | POST /api/admin/orders/{id}/refunds dan /cancel-refund (401/403/400/404/409/422), webhook refund memanggil Finalize idempotent, Deps.Refunds di-wire | go test -p 1 -race ./internal/httpapi/... ./internal/refund/...; check-deps
Fase 11 | pushed | 8e776b0
T40 | selesai | POST /api/orders/{id}/returns: validasi item/alasan/deskripsi/foto Cloudinary, lock order, batas waktu inklusif dari delivered_at (jam disuntik), satu retur aktif, akumulasi jumlah, CanTransition | go test -p 1 -race ./internal/returns/... ./internal/httpapi/...; check-deps
T41 | selesai | GET /api/returns, GET /api/returns/{id}, POST cancel dan ship-back: 404 untuk milik orang lain sebelum 409, transisi lewat CanTransition dengan UPDATE bersyarat | go test -p 1 -race ./internal/returns/... ./internal/httpapi/...; cancel bersamaan hanya satu 200; check-deps
T42 | selesai | GET /api/admin/returns (filter status), detail dengan suggestedRefund pro-rata (math/big, dibatasi sisa), approve dan reject (catatan wajib) dengan lock baris retur, email dan event | go test -p 1 -race ./internal/returns/... ./internal/httpapi/...; check-deps
T43 | selesai | POST /api/admin/returns/{id}/receive: lock order lalu retur lalu varian naik, keputusan harus lengkap, restock tepat sekali (receive ganda/bersamaan: stok naik sekali), sisa memperhitungkan restock refund | go test -p 1 -race -count=3 -run Receive ./internal/returns/; go test -p 1 -race ./internal/httpapi/ -run Receive; check-deps
Fase 10 | pushed | be1a00a
T44 | selesai | POST /api/admin/returns/{id}/refund: jumlah default = saran, Create dengan ReturnRequestID tanpa restock, retur refunded hanya setelah refund succeeded; alur penuh teruji (pending lalu Finalize, gagal lalu coba lagi, stok tidak naik lagi) | go test -p 1 -race -count=3 ./internal/returns/...; go test -p 1 -race ./internal/httpapi/ -run ReturnRefund; check-deps
Fase 12 | pushed | e6e246d
T45 | selesai | 4 endpoint user admin di balik auth.Directory (Clerk + fake): validasi nama/username/password/email, 400 user_rejected, 502 directory_error, hapus diri 409 | go test -p 1 -race ./internal/auth/... ./internal/httpapi/...; go vet
T46 | selesai | POST /webhooks/clerk: verifikasi Svix pada body mentah, idempotensi webhook_events, email Welcome ke email utama, hapus catatan dan 500 jika email gagal | go test -p 1 -race -count=3 -run Clerk ./internal/httpapi/; check-deps
Fase 13 | pushed | a48af67
T47 | selesai | workspace pnpm web/ dengan @core/shared: formatRupiah dan formatPriceRange | pnpm --dir web/shared test; pnpm --dir web/shared check; make test-web check-web
T48 | selesai | @core/shared: tipe API sesuai JSON backend, apiFetch dengan ApiError, uploadToCloudinary (maks 5 MB, hanya image/*) | pnpm --dir web/shared test (10 test); pnpm --dir web/shared check
T49 | selesai | kerangka Astro store (server, node standalone, Clerk, Svelte 5, Tailwind 4) dengan halaman sementara | pnpm --dir web/store check (0 error); pnpm --dir web/store build; pnpm dev lalu curl -sI localhost:4321 → 200
T50 | selesai | Layout store (header, footer, Show signed-in/out), serverApi dan clientApi/clientToken | pnpm --dir web/store check (0 error); build; curl localhost:4321 menampilkan Masuk
T51 | selesai | kerangka Astro admin (port 4322): middleware redirect ke sign-in, halaman sign-in, serverApi/clientApi, chart.js | pnpm --dir web/admin check (0 error); build; curl -sI localhost:4322 → 307 ke /sign-in, /sign-in 200
T52 | selesai | guardAdmin (belum login → sign-in, bukan admin → /unauthorized), AdminLayout, /unauthorized, check-guards masuk make check | pnpm --dir web/admin check; build; make check-guards (0, halaman tanpa guard → 1)
Fase 14 | pushed | a475919
T53 | selesai | halaman sign-in/sign-up store dengan Clerk berbahasa Indonesia dan helper requireUser | pnpm --dir web/store check (0 error); build; /sign-in dan /sign-up 200
T54 | selesai | beranda dan /products: filter kategori, cari, sort, pagination 12 per halaman, rentang harga, pesan error API | pnpm --dir web/store check; build; curl store dengan API+seed: sort=price_asc berurutan, rentang "Rp 99.000 – Rp 119.000", pencarian kosong "Produk tidak ditemukan"
T55 | selesai | keranjang nanostores persistent (fungsi murni dites), CartView validasi ulang harga dan stok, CartBadge di header | pnpm --dir web/store test (6 test); check (0 error); build
T56 | selesai | detail produk /products/[id]: VariantPicker (ukuran, warna, harga dan stok per varian, varian habis dinonaktifkan), gambar mengikuti warna, 404 untuk id tidak valid/tidak ada, lib/variants murni dites | pnpm --dir web/store test (11 test); check (0 error); build; curl dengan API+seed: /products/2 200 rentang Rp 99.000 – Rp 119.000, /products/1, /abc, /999 → 404 "Produk tidak ditemukan"
T57 | selesai | /checkout (requireUser): validasi alamat identik backend (lib/address), cek ongkir, voucher dengan ongkir terpilih, ringkasan, bayar dengan redirect dan penanganan 409 out_of_stock; keranjang dikosongkan hanya setelah sukses; uji login Clerk asli di MANUAL_CHECKS | pnpm --dir web/store test (15 test); check (0 error); build
T58 | selesai | /orders/[id]/result memantau GET /api/orders/{id}/payment tiap 2 detik maksimal 15 kali, tampilan paid/pending/failed/expired/404, interval dibersihkan saat komponen dilepas; status hanya dari API | pnpm --dir web/store check (0 error); build; test (15)
T59 | selesai | /orders (daftar + pagination 10) dan /orders/[id] (item snapshot, alamat, rincian dengan voucher, resi, refund, retur, timeline WIB, tombol lanjut bayar dan ajukan retur hanya jika eligible); lib/labels dites | pnpm --dir web/store test (17 test); check (0 error); build
T60 | selesai | /orders/[id]/return (hanya jika returnEligible), ReturnForm dengan validateReturn sama dengan backend, PhotoUploader ke Cloudinary maks 3 foto, kirim diblokir saat unggah, pesan error API ditampilkan | pnpm --dir web/store test (22 test); check (0 error); build
T61 | selesai | /returns (daftar + pagination) dan /returns/[id] (alasan, item, foto lazy, catatan admin, riwayat waktu, pesan per status), ReturnActions batal dengan konfirmasi dan form resi hanya pada status valid | pnpm --dir web/store test (22 test); check (0 error); build
Fase 15 | pushed | 31198be
T62 | selesai | dashboard admin: grafik chart.js (bar, hanya modul terpakai, destroy saat dibersihkan), kartu retur dan stok menipis, order dan produk terbaru, daftar stok menipis; lib/labels disalin dari store | pnpm --dir web/admin check (0 error); build; make check-guards; test (2)
T63 | selesai | /categories: CategoryManager (tambah dengan slug otomatis, ubah inline, hapus dengan konfirmasi, pesan slug_taken dan category_in_use), slugify dites | pnpm --dir web/admin test (5 test); check (0 error); build; make check-guards
T64 | selesai | /products admin: pencarian, filter kategori, pagination 20, rentang harga, jumlah varian, total stok, tanda produk tanpa varian, DeleteButton generik (endpoint, label); kolom gambar dilewati (lihat Log Deviasi) | pnpm --dir web/admin check (0 error); build; make check-guards
T65 | selesai | form produk admin (tambah dan ubah): matriks varian ukuran × warna dengan tombol harga sama, gambar per warna ke Cloudinary, ubah varian lama hanya SKU/harga, varian baru dan hapus varian; lib/variantMatrix (validasi sama dengan backend) dites | pnpm --dir web/admin test (13 test); check (0 error); build; make check-guards
T66 | selesai | /stock (cari, filter stok menipis, pagination, stok merah <= batas) dan /stock/[variantId] (info varian, StockAdjust dengan validasi delta dan catatan, riwayat dengan alasan berlabel dan tautan order/retur) | pnpm --dir web/admin check (0 error); build; make check-guards
T67 | selesai | /vouchers (daftar + pagination, pemakaian, status), /vouchers/new dan /vouchers/[id] dengan VoucherForm (kode terkunci saat ubah, datetime-local ke ISO UTC); lib/voucherForm sama dengan backend dan dites; DeleteButton menerima pesan per kode error | pnpm --dir web/admin test (20 test); check (0 error); build; make check-guards
T68 | selesai | /orders admin (filter status, cari id/email, pagination 20) dan /orders/[id] (pelanggan, item, alamat, rincian dengan refundableAmount, pembayaran, pengiriman, refund, retur, timeline); label status pembayaran/pengiriman dilengkapi | pnpm --dir web/admin check (0 error); build; make check-guards
T69 | selesai | OrderActions (buat pengiriman, simulasi status khusus dummy lewat PUBLIC_SHIPPING_SIMULATION, refund, batalkan & refund dengan konfirmasi), RefundForm dengan restock per item; lib/refundForm dites (batas jumlah, alasan, restock) | pnpm --dir web/admin test (25 test); check (0 error); build; make check-guards
T70 | selesai | /returns admin (filter status, pagination 20) dan /returns/[id] (alasan, deskripsi, foto lazy, item, catatan admin, resi, ringkasan order, suggestedRefund, riwayat waktu) | pnpm --dir web/admin check (0 error); build; make check-guards
T71 | selesai | ReturnActions: setujui/tolak (catatan wajib saat tolak), tandai diterima dengan restock per item, refund dengan nilai awal saran dan batas sisa; pesan error API ditampilkan | pnpm --dir web/admin check (0 error); build; make check-guards
T72 | selesai | /users (daftar + pagination), /users/new (UserForm, satu email), /users/[id] (detail, hapus dengan pesan cannot_delete_self dan redirect); lib/userForm sama dengan backend dan dites; DeleteButton mendapat redirectTo | pnpm --dir web/admin test (29 test); check (0 error); build; make check-guards
Fase 16 | pushed | 68dfb70
T73 | selesai | README (arsitektur, mulai cepat, port, Makefile, env, akun eksternal, keamanan), docs/INTEGRATIONS.md disesuaikan dengan kode final, docs/plan/REPORT.md | make check; go test -p 1 -race -count=3 ./...; make up migrate seed (2x seed); pnpm -C web -r build; make check-deps check-guards; grep kata terlarang pada README docs kosong; API /health 200
Fase 17 | pushed | 5a60501
T74 | selesai | 12 foto Unsplash, satu per warna produk, tanpa merek menonjol; kredit di docs/KREDIT_FOTO.md | 12 URL menjawab 200; lembar foto ditinjau
T75 | selesai | internal/seed dipakai cmd/seed dan cmd/api, tiap paket jalan sekali (seed_runs), foto admin tidak ditimpa, SEED_ON_START bawaan false | go test -p 1 -race ./internal/seed/...; API pada database kosong mengisi 6 produk dan 16 banner
T76 | selesai | migrasi 00004, internal/banner (10 slot, validasi tautan dan gambar), GET publik dan CRUD admin | go test -p 1 -race ./internal/httpapi/ -run Banner
T77 | selesai | banner awal sama dengan desain Promo, produk ditautkan lewat slug | go test -p 1 ./internal/seed/...
T78 | selesai | /banners admin: daftar per letak dengan status Tampil/Cadangan/Nonaktif, form sesuai slot, unggah gambar atau URL | pnpm --dir web/admin test (39 test); check (0 error); build; buat, ubah, nonaktifkan, hapus di browser
T79 | selesai | beranda, bar atas, dan voucher halaman Produk membaca /api/banners; sizedImage mengecilkan foto Cloudinary dan Unsplash; tanpa banner halaman tetap tampil | pnpm --dir web/store test (31 test); check (0 error); build; perbandingan layar 390, 820, 1440
T80 | selesai | README, PLAN, MANUAL_CHECKS, KREDIT_FOTO | make lint test check-deps check-guards check-web
T81 | selesai | migrasi 00005 (products.photos, maksimal 10), galeri di form produk (unggah banyak, urutkan, hapus), kaca pembesar dan foto layar penuh di detail produk; perbaikan: kolom "Harga sama untuk semua" tidak lagi memblokir tombol simpan | make lint test check-deps check-guards check-web; uji browser 375, 820, 1280, 1440
T82 | selesai | beranda bercerita: foto pembuka terbuka seperti tirai, satu produk terbaru per kategori menumpuk lalu menyebar jadi satu setelan dengan harga total, gerak khusus tiap banner; truk pengiriman, angka odometer, dan kode voucher yang dicap di bagian info; Ide setelan jadi slider otomatis dengan titik dan kartu produk per foto (slot gallery kini 6 foto); tata letak di CSS (varian cerita:), gerak di web/store/src/scripts/story.ts; tanpa JavaScript, dengan gerak dikurangi, atau di layar pendek halaman tampil statis; daftar Kategori lama diganti adegan setelan | make lint test check-deps check-guards check-web; build store; uji gulir 360, 390, 820, 1024, 1440, gerak dikurangi, fokus keyboard
