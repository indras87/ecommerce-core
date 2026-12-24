# Skenario tes

Daftar skenario per API dan per fitur, beserta tes yang memeriksanya. Nama berawalan `Test` ada di `backend/`; baris store dan admin menunjuk berkas `.test.ts`. Yang dicantumkan adalah tes utama per skenario; aturan yang lebih kecil diuji di berkas yang sama.

## Menjalankan

| Apa | Perintah |
| --- | --- |
| Semua tes backend (butuh PostgreSQL, database berakhiran `_test`) | `make test` |
| Satu API saja, contoh retur | `cd backend && go test ./internal/httpapi -run Return` |
| Tes store, admin, atau shared | `cd web && pnpm --filter store test` (ganti `store` dengan `admin` atau `@core/shared`) |

Tes tidak menghubungi Clerk, Midtrans, Cloudinary, atau server email sungguhan. Semuanya diganti tiruan.

## 1. Berlaku untuk semua API

Daftar rute ada di `backend/internal/httpapi/contract_test.go`. Rute baru yang belum didaftarkan membuat tes gagal.

| Skenario | Hasil yang diharapkan | Tes |
| --- | --- | --- |
| Ada rute baru yang belum didaftarkan | Tes gagal dan menyebut rutenya | `TestContractCoversEveryRoute` |
| Tanpa token, atau token palsu | 401 `unauthorized` | `TestContractAccess` |
| Pelanggan memanggil API admin | 403 `forbidden` | `TestContractAccess` |
| Rute publik tanpa login | Tidak pernah 401 atau 403 | `TestContractAccess` |
| Webhook tanpa tanda tangan, walau membawa token admin | `invalid_signature` | `TestContractAccess` |
| `{id}` berupa huruf, 0, negatif, pecahan, terlalu besar, atau tidak ada | 404 `not_found` | `TestContractInvalidID` |
| Body kosong, terpotong, bukan objek, berisi field asing, atau lebih dari 1 MB | 400 `invalid_json` | `TestContractInvalidJSON` |
| `limit` di luar 1–100, `offset` negatif atau terlalu besar | 400 | `TestContractPaging`, `TestParsePage` |
| Daftar kosong | `{"items":[],"total":0}`, bukan `null` | `TestContractPaging`, `TestPageItemsNeverNull` |
| Database mati | 500 tanpa membocorkan detail | `TestContractDatabaseDown` |
| Satu query gagal di titik mana pun, termasuk saat commit | 500, dan tidak ada data yang tersimpan setengah jalan (kecuali ubah voucher dan banner, lihat bagian 9) | `TestEveryQueryFailsCatalogAndSettings`, `TestEveryQueryFailsOrdersAndReturns` |
| Panic di handler | 500 generik, server tetap hidup | `TestRecoverer` |
| Alamat tidak dikenal | 404 berbentuk JSON | `TestNotFoundJSON` |
| Asal CORS | Hanya asal yang diizinkan | `TestCORS` |
| Teks pencarian berisi NUL atau UTF-8 rusak | 400 | `TestSearchParamsRejectNULAndInvalidUTF8` |

## 2. API publik

| API | Skenario | Tes |
| --- | --- | --- |
| `GET /health` | Sehat: 200. Database mati: 503 `db_unavailable` | `TestHealth`, `TestHealthDatabaseDown` |
| `GET /api/categories` | Terbuka tanpa login, urutan tetap | `TestCategoriesPublicList` |
| `GET /api/products` | Produk tanpa varian disembunyikan | `TestPublicHidesProductsWithoutVariants` |
| | Rentang harga, urut harga, filter kategori, pencarian | `TestPublicListPriceRange`, `TestPublicListSortByMinPrice`, `TestPublicFiltersAndSearch` |
| | Halaman dan batasnya | `TestPublicPaginationAndLimits` |
| `GET /api/products/{id}` | Detail dengan sampai 10 foto sesuai urutan | `TestProductPhotos` |
| `GET /api/banners` | Hanya banner aktif, urut sesuai pengaturan | `TestBannerCRUD`, `TestBannerUrutan` |
| `POST /api/cart/validate` | Tersedia; stok kurang; varian dihapus dengan urutan tetap | `TestCartValidateAvailable`, `TestCartValidateInsufficientStock`, `TestCartValidateNotFoundKeepsOrder` |
| | Batas jumlah item dan jumlah barang; varian 0 atau negatif | `TestCartValidateLimits`, `TestVariantIDBelowOne` |

## 3. Voucher, ongkir, dan checkout

| API | Skenario | Tes |
| --- | --- | --- |
| `POST /api/vouchers/check` | Hitungan potongan; pengecekan tidak memakai kuota | `TestVoucherCheckPreview`, `TestPreviewDoesNotConsumeQuota` |
| | Tidak ada, belum mulai, kedaluwarsa, nonaktif, minimum belanja, kuota habis | `TestVoucherCheckErrors`, `TestValidateErrorCodes`, `TestValidateOrderAndBoundary` |
| | Batas per pengguna dihitung dari akun yang login | `TestVoucherCheckPerUserLimitUsesLoggedInUser` |
| | Persen, nominal, gratis ongkir; potongan tidak melebihi harga; angka besar tidak meluap | `TestComputeAllTypes`, `TestComputeNeverExceeds`, `TestComputeNoOverflow` |
| `POST /api/shipping/rates` | Berat dihitung dari database, bukan dari browser | `TestShippingRatesWeightFromDatabase` |
| | Alamat tidak valid; penyedia ongkir gagal (502) | `TestShippingRatesValidation`, `TestAddressValidate`, `TestShippingRatesProviderError` |
| `POST /api/checkout` | Berhasil: order dan pembayaran tercatat, stok berkurang | `TestCheckoutSuccess` |
| | Harga dari browser diabaikan | `TestCheckoutIgnoresClientPrice`, `TestCheckoutPriceComesFromDatabase` |
| | Tanpa email, item kosong, lebih dari 50 item, jumlah 0 atau 21, varian ganda, alamat salah | `TestCheckoutInputErrorCodes`, `TestCheckoutInputValidation`, `TestCheckoutRejectsControlCharacters` |
| | Stok kurang: sebut semua barangnya, tidak ada yang tersimpan | `TestCheckoutOutOfStock409`, `TestCheckoutOutOfStockListsAllAndRollsBack` |
| | Voucher gagal dipakai: semuanya batal | `TestCheckoutVoucherFailureRollsBackEverything` |
| | Total nol ditolak dan voucher tidak terpakai | `TestCheckoutTotalZeroRejected` |
| | Dua pembeli berebut stok atau kuota terakhir: satu menang | `TestCheckoutConcurrentLastStock`, `TestCheckoutConcurrentVoucherQuota` |
| | Penyedia pembayaran gagal: order dibatalkan, stok dan voucher kembali | `TestCheckoutProviderFailureCompensates`, `TestCheckoutPaymentInfoSaveFailureCompensates` |
| | Pembeli menutup browser saat proses berjalan | `TestStartPaymentCompensatesWhenRequestContextCancelled` |
| | Satu query gagal di titik mana pun: stok dan voucher utuh, tidak ada order menggantung | `TestEveryQueryFailsCheckout` |

## 4. Pembayaran

| API | Skenario | Tes |
| --- | --- | --- |
| `POST /webhooks/payments/{provider}` | Lunas: status, waktu, metode, dan email | `TestWebhookPaid`, `TestApplyPaymentPaid`, `TestApplyPaymentStoresMethod` |
| | Gagal atau kedaluwarsa: order batal, stok dan voucher kembali | `TestWebhookFailedAndExpiredCancel` |
| | Notifikasi ganda atau mundur diabaikan | `TestWebhookDuplicatePaid`, `TestWebhookRegressIgnored` |
| | Tanda tangan salah, jumlah berbeda, referensi asing | `TestWebhookInvalidSignature`, `TestWebhookAmountMismatch400`, `TestWebhookUnknownReference404` |
| | Isi rusak atau status asing | `TestWebhookUnusableNotification` |
| | Lunas dan gagal datang bersamaan | `TestWebhookPaidAndFailedRace`, `TestApplyPaymentPaidVsFailedRace` |
| | Uang masuk setelah order batal: dicatat untuk ditangani admin | `TestApplyPaymentPaidAfterCancelRecorded` |
| | Satu query gagal: tidak ada perubahan dan email tidak terkirim | `TestEveryQueryFailsPaymentWebhook` |
| `GET /api/orders/{id}/payment` | Status ditanyakan ke penyedia; bentuk jawaban; milik orang lain 404 | `TestPaymentStatusDitanyakanKeProvider`, `TestUserOrderPaymentJSONShape`, `TestUserOrdersOwnership404` |
| `/dummy/payments` | Hanya terpasang untuk penyedia tiruan; pilih metode; tidak bisa dipakai mengalihkan ke situs lain | `TestPaymentPagesMountedOnlyWhenProvided`, `TestDummyPagePilihMetode`, `TestDummyNoOpenRedirect` |
| | Formulir rusak, webhook mati atau menolak | `TestDummyNotifyFailures`, `TestDummyNotifySignsAndRedirects` |
| Midtrans | Pembuatan transaksi, pemetaan status, nama metode di struk | `TestCreatePayment`, `TestParseNotificationStatus`, `TestMetodeUntukStruk` |
| | Tanda tangan, isi rusak, jaringan putus | `TestParseNotificationSignature`, `TestParseNotificationUnreadable`, `TestCheckStatusUnusual` |
| | Refund tidak jelas hasilnya: tetap diproses, tidak dianggap gagal | `TestRefund`, `TestCheckStatusUnusual` |
| Order kedaluwarsa (job) | Hanya order yang lewat waktu; dua proses tidak membatalkan dua kali; bersamaan dengan webhook | `TestExpireCancelsOnlyExpiredPending`, `TestExpireTwoRunnersNoDouble`, `TestExpireVsPaidWebhookRace` |
| | Database gagal: order utuh, putaran berikutnya menyelesaikan | `TestExpireEveryQueryFails` |

## 5. Pesanan pelanggan

| API | Skenario | Tes |
| --- | --- | --- |
| `GET /api/orders` | Hanya milik sendiri, terbaru dulu, berhalaman | `TestUserOrdersListNewestFirstAndPaged`, `TestUserOrdersRequireLogin` |
| `GET /api/orders/{id}` | Isi lengkap; milik orang lain 404 | `TestUserOrderViewContent`, `TestUserOrdersOwnership404` |
| | Catatan internal admin tidak terlihat pelanggan | `TestOrderEventsHideAdminDataFromCustomer` |
| | Tautan bayar hanya selama menunggu; belum dikirim: pengiriman `null` | `TestUserOrderRedirectURLOnlyWhilePending`, `TestUserOrderNoShipmentIsNull` |
| | Batas 7 hari retur tepat di tepi waktunya | `TestReturnEligibleBoundary` |

## 6. Pengiriman

| API | Skenario | Tes |
| --- | --- | --- |
| `POST /api/admin/orders/{id}/shipment` | Berhasil: resi tersimpan, order dikirim | `TestCreateShipmentSuccess`, `TestCreateShipmentMovesOrderToShipped` |
| | Belum dibayar, sudah ada, atau diklik bersamaan: satu pengiriman saja | `TestCreateShipmentErrors`, `TestCreateShipmentConcurrentRequests`, `TestCreateShipmentOnlyOnceAcrossInstances` |
| | Kurir gagal atau jawabannya tidak lengkap: order tetap dibayar | `TestCreateShipmentProviderFailureLeavesOrderPaid`, `TestCreateShipmentRejectsUnusableAnswer` |
| | Satu query gagal: order tetap dibayar tanpa pengiriman | `TestEveryQueryFailsShipment` |
| Email "sedang dikirim" | Sekali, setelah pengiriman tersimpan; berisi resi, tanpa nomor telepon; tidak terkirim saat kurir gagal; server email mati tidak menggagalkan pengiriman | `TestCreateShipmentSendsEmail`, `TestCreateShipmentSurvivesMailFailure`, `TestOrderShipped` |
| `POST /api/admin/orders/{id}/shipment/simulate-next` | Urutan status; hanya untuk kurir tiruan; order harus sedang dikirim; simulator mati 502 | `TestSimulateNextSequence`, `TestSimulateRouteAbsentWhenNotDummy`, `TestSimulateNextRejectsOrderNotShipped`, `TestSimulateProviderError502` |
| `POST /webhooks/shipping/{provider}` | Diterima satu kali walau notifikasi ganda; resi asing 404; tanda tangan salah 401 | `TestShippingWebhookDeliveredIdempotent`, `TestShippingWebhookUnknownTracking404`, `TestShippingWebhookInvalidSignature401` |
| | Status mundur diabaikan; gagal kirim tidak mengubah order | `TestShippingRegressIgnored`, `TestShippingFailedKeepsOrderShipped` |
| | Satu query gagal: tidak ada perubahan | `TestEveryQueryFailsShippingWebhook` |

## 7. Refund

| API | Skenario | Tes |
| --- | --- | --- |
| `POST /api/admin/orders/{id}/refunds` | Sebagian lalu penuh; jumlah dan alasan tidak valid; status order salah | `TestRefundEndpointPartialThenFull`, `TestRefundEndpointErrors`, `TestRefundValidationAndStates` |
| | Dua admin bersamaan tidak bisa melebihi sisa | `TestRefundConcurrentExceedsRemaining` |
| | Stok hanya kembali setelah refund berhasil, tidak melebihi yang dibeli | `TestRestockOnlyOnSucceeded`, `TestRestockExceeds` |
| | Penyedia menolak: sisa kembali. Tidak menjawab: tetap diproses | `TestProviderErrorFailsRefundAndFreesRemaining`, `TestProviderTimeoutLeavesRefundPending` |
| | Database gagal setelah penyedia dipanggil: tetap diproses, tidak bisa direfund dua kali | `TestEveryQueryFailsRefund` |
| `POST /api/admin/orders/{id}/cancel-refund` | Semua dana dan stok kembali | `TestCancelRefundRestocksAll`, `TestCancelAndRefundRestocksAllRemaining` |
| Webhook refund | Berhasil, gagal, ganda, dan query gagal | `TestRefundWebhookFinalize`, `TestRefundWebhookFailedKeepsRemaining`, `TestFinalizeConcurrentAppliesOnce`, `TestEveryQueryFailsRefundWebhook` |

## 8. Retur

| API | Skenario | Tes |
| --- | --- | --- |
| `POST /api/orders/{id}/returns` | Berhasil, juga tanpa foto | `TestSubmitReturnAuthAndShape`, `TestReturnWithoutPhotosIsEmptyList` |
| | Belum diterima, lewat 7 hari, jumlah melebihi, foto dari luar Cloudinary | `TestSubmitReturnErrors`, `TestSubmitReturnWindowAndActive`, `TestSubmitWindowBoundary` |
| | Hanya satu retur berjalan per order, juga saat dikirim bersamaan | `TestSubmitOneActivePerOrder`, `TestSubmitReturnConcurrentRequests` |
| `GET /api/returns`, `GET /api/returns/{id}` | Isi, urutan, milik orang lain 404 | `TestReturnListAndDetailShape`, `TestReturnCustomerOwnership404` |
| `POST /api/returns/{id}/cancel` | Hanya sebelum ditinjau | `TestReturnCancelEndpoint`, `TestReturnCancelOnlyFromRequested` |
| `POST /api/returns/{id}/ship-back` | Hanya setelah disetujui; kurir dan resi diperiksa | `TestShipBackEndpoint`, `TestShipBackOnlyFromApproved`, `TestShipBackValidation` |
| `GET /api/admin/returns`, `GET /api/admin/returns/{id}` | Filter status; saran jumlah refund | `TestReturnsAdminListFilter`, `TestReturnsAdminDetailSuggestedRefund`, `TestSuggestRefundProRata` |
| `POST /api/admin/returns/{id}/approve`, `.../reject` | Catatan wajib saat menolak; dua admin bersamaan | `TestReturnsAdminApproveReject`, `TestRejectRequiresNote`, `TestReviewConcurrentApproveReject` |
| `POST /api/admin/returns/{id}/receive` | Stok kembali sekali; keputusan harus lengkap | `TestReceiveEndpoint`, `TestReceiveRestocksOnce`, `TestReceiveDecisionsComplete` |
| `POST /api/admin/returns/{id}/refund` | Alur lengkap; stok tidak ditambah lagi; bisa diulang setelah gagal | `TestReturnRefundEndpointFlow`, `TestReturnRefundDoesNotRestockAgain`, `TestReturnRefundProviderFailureAllowsRetry` |

## 9. Kelola toko (admin)

| API | Skenario | Tes |
| --- | --- | --- |
| Kategori | Nama dan slug tidak valid, slug ganda, masih dipakai produk | `TestCategoriesValidation`, `TestCategoryInUse`, `TestCategoriesAdminAuth` |
| Produk | Buat dengan varian, ubah, hapus; SKU ganda; nama sama bersamaan mendapat slug berbeda | `TestCreateProductWithVariants`, `TestUpdateAndDeleteProduct`, `TestCreateProductDuplicateSKU`, `TestCreateProductConcurrentSameNameGetsUniqueSlugs` |
| | Isian di luar batas (deskripsi 5001, berat 0, kategori tidak ada) | `TestCreateProductRejectsInvalidInput`, `TestProductInputEdges` |
| Varian | Tambah ganda; ubah harga; hapus tanpa merusak order lama | `TestAddVariantDuplicate`, `TestUpdateVariantPriceChangesMinPrice`, `TestDeleteVariantKeepsOrderSnapshot` |
| Stok | Daftar, stok menipis, riwayat, penyesuaian, tidak bisa negatif, bersamaan | `TestInventoryReadListsAndAuth`, `TestLowStockInclusiveThreshold`, `TestMovementsFilter`, `TestAdjustEndpoint`, `TestAdjustConcurrent` |
| Voucher | Setiap tipe, kode ganda, isian salah, sudah dipakai tidak bisa dihapus | `TestVoucherAdminCreateEachType`, `TestVoucherAdminCodeTakenCaseInsensitive`, `TestVoucherAdminValidation`, `TestVoucherUsedCountAndDeleteInUse` |
| Banner | Setiap letak, isian salah, tautan berbahaya (`javascript:`, `//situs`) | `TestBannerValidasi`, `TestBannerInputEdges`, `TestBannerAkses` |
| Pesanan | Filter status dan pencarian; sisa yang bisa direfund | `TestAdminOrdersFilter`, `TestAdminOrderDetailRefundable` |
| Dashboard dan angka menu | Toko kosong, periode 30 hari, porsi kategori, produk yang sudah dihapus, batas bulan | `TestDashboardEmpty`, `TestDashboardSalesWindow`, `TestDashboardSharesAndTopProducts`, `TestDashboardDeletedProductShare`, `TestAdminCounts`, `TestOrdersChartUsesUTCMonthAndCrossesYear` |
| User | Buat, lihat, hapus; tidak bisa menghapus diri sendiri; kata sandi tidak pernah dikembalikan; Clerk mati 502 | `TestUsersAdminCRUD`, `TestUsersValidation`, `TestUsersCannotDeleteSelf`, `TestUsersPasswordNotReturned`, `TestUsersDirectoryFailureIs502`, `TestUsersListDirectoryError502` |

Ubah voucher (`PUT /api/admin/vouchers/{id}`) dan ubah banner (`PUT /api/admin/banners/{id}`) menyimpan dulu, lalu membaca ulang. Bila pembacaan ulang gagal, admin melihat 500 padahal perubahan sudah tersimpan. Menyimpan ulang aman karena hasilnya sama.

## 10. Akun dan email

| Bagian | Skenario | Tes |
| --- | --- | --- |
| `POST /webhooks/clerk` | Tanda tangan, event ganda, isi rusak, tanpa email utama | `TestClerkWebhookSignature`, `TestClerkWebhookIdempotent`, `TestClerkWebhookUnusableEvent` |
| | Email gagal terkirim atau database gagal: Clerk bisa mengirim ulang | `TestClerkWebhookRetryOnMailFailure`, `TestEveryQueryFailsClerkWebhook` |
| Token login | Tanpa token, asal aplikasi salah, bukan admin | `TestClerkVerifierRejectsMissingToken`, `TestClerkVerifierAuthorizedParty`, `TestRequireAdmin403` |
| Email | Isi aman dari HTML; server menolak di tiap tahap; login SMTP; server diam tidak menahan proses | `TestTemplatesEscape`, `TestSMTPRejectedAtEachStep`, `TestSMTPAuth`, `TestSMTPSilentServerTimesOutWithoutLeak` |
| Konfigurasi | Nilai wajib, angka dan durasi salah, penyedia tidak dikenal | `TestLoadMissingRequired`, `TestLoadRejectsBadNumbers`, `TestLoadRejectsUnknownProvider` |
| Data contoh | Aman diulang dan dijalankan bersamaan; gagal tidak menyisakan data; kategori atau produk yang dihapus admin | `TestSeedIdempotent`, `TestSeedBersamaan`, `TestSeedGagalTidakSetengahJalan`, `TestSeedKategoriDihapusAdmin`, `TestSeedBannerTanpaProduk` |

## 11. Store

| Fitur | Skenario | Berkas |
| --- | --- | --- |
| Keranjang | Tambah, ubah, hapus; angka di ikon menunggu animasi; stok kurang dan produk dihapus menahan checkout; harga ikut server; server gagal; jawaban terlambat tidak mengembalikan barang yang sudah dihapus; keranjang kosong | `store/src/components/cart.test.ts`, `store/src/stores/cart.test.ts` |
| Checkout | Alamat salah; alur lengkap sampai halaman bayar; voucher ditolak; ganti kurir; stok habis saat bayar; klik Bayar dua kali; alamat diubah selagi ongkir dihitung | `store/src/components/checkout.test.ts`, `store/src/lib/address.test.ts` |
| Halaman hasil bayar | Lunas dengan struk, struk gagal dimuat, gagal, kedaluwarsa, bukan miliknya, menunggu (15 kali cek), jaringan putus | `store/src/components/order.test.ts` |
| Struk | Isi lengkap; diskon dan refund hanya bila ada | `store/src/components/order.test.ts`, `store/src/lib/receipt.test.ts` |
| Retur | Isian kosong, barang dan jumlah yang dipilih, unggah foto (batas 3, 5 MB, bukan gambar), kirim resi, batal | `store/src/components/order.test.ts`, `store/src/lib/returnForm.test.ts` |
| Halaman produk | Pilih warna dan ukuran, kombinasi habis, batas stok, tambah ke keranjang, animasi gagal | `store/src/components/product.test.ts`, `store/src/lib/variants.test.ts` |
| Foto produk | Galeri mengikuti warna, layar penuh, panah, perbesar, kaca pembesar hanya untuk mouse | `store/src/components/product.test.ts`, `store/src/lib/gallery.test.ts` |
| Unggah foto | Bar dan persen tiap foto, "Memproses…", tanda selesai, urutan tetap, satu gagal | `store/src/components/order.test.ts` |
| Slider beranda | Jalan sendiri tiap 4 detik, berhenti di luar layar, titik, geser jari | `store/src/components/product.test.ts`, `store/src/lib/slider.test.ts` |
| Login dan menu | Tamu dialihkan lalu kembali ke halaman semula; menu tetap tampil saat API mati | `store/src/lib/server.test.ts` |

## 12. Admin

| Fitur | Skenario | Berkas |
| --- | --- | --- |
| Akses halaman | Tamu ke halaman masuk, pelanggan ditolak | `admin/src/lib/server.test.ts` |
| Pesanan | Tombol sesuai status, buat pengiriman, simulasi, batal dan refund dengan konfirmasi | `admin/src/components/order.test.ts` |
| Refund dan retur | Batas jumlah, alasan, stok per barang, saran refund, penolakan server | `admin/src/components/order.test.ts`, `admin/src/lib/refundForm.test.ts` |
| Stok | Perubahan 0 atau pecahan, catatan wajib, stok negatif | `admin/src/components/order.test.ts` |
| Produk | Isian wajib, buat lengkap, ubah hanya yang berubah, simpan ulang setelah gagal di tengah, hapus varian, unggahan belum selesai | `admin/src/components/catalog.test.ts`, `admin/src/lib/variantMatrix.test.ts` |
| Foto | Urutkan, hapus, batas 10, sebagian gagal, ganti lewat URL; bar kemajuan dan tanda selesai; koneksi putus menghentikan antrean | `admin/src/components/catalog.test.ts` |
| Kategori, voucher, banner, user | Isian salah, simpan, bentrok, hapus dengan konfirmasi | `admin/src/components/catalog.test.ts` |
| Grafik | Angka grafik sama dengan tabel untuk pembaca layar | `admin/src/components/catalog.test.ts` |
| Pengiriman foto (store dan admin) | Kemajuan, koneksi lambat tidak diputus, berhenti setelah 30 detik tanpa kemajuan, alamat wilayah lain | `shared/src/cloudinary.test.ts` |
| Letak banner | Daftar dan kolom wajib sama persis antara admin dan backend | `shared/src/catalog.test.ts` |

## 13. Ulasan pembeli

| API atau bagian | Skenario | Tes |
| --- | --- | --- |
| `PUT /api/orders/{id}/reviews` | Alur lengkap: kirim, tampil di produk, dibalas, disembunyikan, diubah, ditampilkan lagi | `TestReviewFullFlow` |
| | Bintang 0 atau 6, tulisan 1001 karakter, 4 foto, foto dari luar Cloudinary, barang ganda atau dari order lain, order milik orang lain | `TestReviewSubmitErrors` |
| | Order yang belum diterima, dibatalkan, atau direfund ditolak | `TestReviewSubmitErrors` |
| | Dikirim bersamaan: tetap satu ulasan per barang | `TestReviewConcurrentSubmitKeepsOne` |
| | Produk sudah dihapus: ulasan lama masih bisa diubah, ulasan baru ditolak | `TestReviewProductDeleted` |
| `GET /api/products/{id}/reviews` | Saringan foto dan bintang, halaman, rata-rata tanpa ulasan tersembunyi, produk tanpa ulasan | `TestReviewListPublic` |
| `GET /api/admin/reviews`, `PUT .../{id}/reply` | Saringan belum dibalas, bintang 1–2, disembunyikan; balasan terlalu panjang; hapus balasan | `TestReviewListPublic` |
| Email ajakan | Sekali saja saat barang diterima; tidak dikirim bila semua produknya sudah dihapus | `TestDeliveredSendsReviewInviteOnce`, `TestReviewInvite` |
| Nama pembeli | Disingkat ("Rani P."), kosong menjadi "Pembeli" | `TestReviewerName` |
| Store: formulir | Tanpa bintang, beberapa barang, ubah, tersembunyi, ditolak server, koneksi putus, klik dua kali, foto belum selesai | `store/src/components/review.test.ts` |
| Store: halaman produk | Belum ada ulasan, saringan, muat lagi, gagal lalu coba lagi, jawaban terlambat, foto diperbesar | `store/src/components/review.test.ts` |
| Admin | Balas, ubah, hapus balasan; sembunyikan dengan konfirmasi; tampilkan lagi; gagal | `admin/src/components/review.test.ts` |

## 14. Kebijakan, SEO, dan pembatas permintaan

| Bagian | Skenario | Tes |
| --- | --- | --- |
| Identitas toko | Kolom kosong terdeteksi; batas retur 7 hari | `shared/src/shop.test.ts` |
| Checkout | Tautan syarat dan privasi ada di ringkasan | `store/src/components/checkout.test.ts` |
| SEO | Potong deskripsi, canonical, JSON-LD aman, stok dan rating, robots, sitemap, halaman pribadi tidak diindeks | `store/src/lib/seo.test.ts` |
| Pembatas | Voucher ke-11 ditolak 429 dengan `Retry-After`; pengguna lain tidak terdampak; header IP palsu tidak lolos; panggilan server toko tidak dibatasi; aman bersamaan | `TestRateLimitVoucher`, `TestRateLimitIgnoresSpoofedIP`, `TestRateLimitSkipsServerSideCalls`, `TestLimiterConcurrent` |

## 15. Bintang, alamat, WhatsApp, panduan ukuran

| Bagian | Skenario | Tes |
| --- | --- | --- |
| Bintang daftar produk | Rata-rata tanpa ulasan tersembunyi; tanpa ulasan tidak tampil | `TestPublicListRating`, `shared/src/rating.test.ts` |
| Alamat lama | Paling banyak 5, tanpa duplikat, milik sendiri; terisi otomatis dan bisa diganti | `TestRecentAddresses`, `store/src/components/checkout.test.ts` |
| WhatsApp | Nomor dinormalkan; kosong = tautan tidak tampil | `shared/src/shop.test.ts` |
| Panduan ukuran | Format salah ditolak, tidak dikirim = tetap; dialog buka-tutup | `TestCategorySizeGuide`, `shared/src/sizeGuide.test.ts`, `store/src/components/product.test.ts` |

## 16. Ekspor dan cetak (admin)

| Bagian | Skenario | Tes |
| --- | --- | --- |
| `GET /api/admin/orders/export` | Isi dan kolom, BOM, batas hari WIB, saringan status, telepon dan rumus aman | `TestOrdersExport`, `TestCSVCells` |
| | Rentang atau tanggal salah, lebih dari 366 hari | `TestOrdersExportLimits` |
| Cetak label | Id tidak valid dibuang, paling banyak 20 | `admin/src/lib/print.test.ts` |

## 17. Wishlist dan kabar stok

| Bagian | Skenario | Tes |
| --- | --- | --- |
| `/api/wishlist` | Simpan dan hapus berulang, milik orang lain tidak terlihat, produk hilang ikut hilang, batas 200 | `TestWishlistFlow`, `TestWishlistLimit` |
| `POST /api/stock-alerts` | Diulang, stok masih ada, tanpa email, varian tidak ada | `TestStockAlertRules` |
| Pekerjaan kabar stok | Sekali per permintaan walau berjalan bersamaan | `TestRestockSendsOnce` |
| Toko | Tombol wishlist (tamu, simpan, gagal), "Kabari saya" di varian habis | `store/src/components/wishlist.test.ts`, `store/src/components/product.test.ts` |

## 18. Harga promo

| Bagian | Skenario | Tes |
| --- | --- | --- |
| Rumus | Sedetik sebelum/tepat mulai dan selesai, pembulatan Rp100 | `TestSaleWindow`, `shared/src/sale.test.ts` |
| Harga di semua tempat | Daftar, detail, keranjang, voucher sama; admin melihat harga dasar; atur, biarkan, hapus promo | `TestSalePriceEverywhere`, `TestSaleValidation` |
| Checkout | Harga satuan promo, voucher dari harga promo, harga berubah ditolak tanpa mengubah stok atau kuota | `TestCheckoutSalePriceAndVoucher`, `TestCheckoutPriceChanged` |
| Toko dan admin | Total baru dan bayar ulang; formulir promo | `store/src/components/checkout.test.ts`, `admin/src/components/catalog.test.ts` |

## 19. Catatan perubahan admin

| Bagian | Skenario | Tes |
| --- | --- | --- |
| Pencatatan | Sukses dicatat dengan email, gagal tidak; kata sandi tidak tersimpan; semua rute admin punya label | `TestAuditRecords`, `TestAuditLabelsCoverAllRoutes` |
| | Gagal mencatat tidak menggagalkan perubahan | `TestAuditFailureDoesNotBlock` |

## 20. Server, backup, dan pemantau error

| Bagian | Skenario | Tes |
| --- | --- | --- |
| Konfigurasi production | Provider dummy, seed otomatis, dan alamat bukan https ditolak; staging boleh | `TestProductionRefusesUnsafeConfig` |
| Pemantau error | Hanya error; atribut terbatas; email dan telepon disaring; tidak menahan proses | `TestReportFiltersPersonalDataAndOnlyErrors`, `TestSentrySendsAndNeverBlocks`, `shared/src/report.test.ts` |
| Backup | `deploy/backup/restore-check.sh` membandingkan jumlah baris semua tabel | dijalankan manual |

## Belum dijangkau tes otomatis

Bagian ini masih diperiksa manual lewat [MANUAL_CHECKS.md](plan/MANUAL_CHECKS.md):

- Gerakan GSAP (beranda, footer, halaman masuk, barang terbang ke keranjang) dan tampilan di layar.
- Halaman Astro secara utuh, serta login Clerk dan pembayaran Midtrans yang sungguhan.
- Program utama `cmd/api` dan `cmd/seed`; hanya rangkaian simulasi kirimnya yang diuji.
