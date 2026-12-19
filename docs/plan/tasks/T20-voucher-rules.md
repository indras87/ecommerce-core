# T20: Aturan voucher: validasi dan hitung diskon

**Fase:** 5 | **Bergantung pada:** T19 | **Perkiraan:** 75 menit

## Tujuan
Membuat logika murni voucher (tanpa database): validasi dengan kode error spesifik dan perhitungan potongan.

## File
- Buat: `backend/internal/voucher/voucher.go`
- Buat: `backend/internal/voucher/voucher_test.go`
- Ubah: -

## Langkah
1. `voucher.go`: `type Voucher struct{ ID int64; Code, Type string; Value int64; MaxDiscount *int64; MinSubtotal int64; StartsAt, EndsAt time.Time; UsageLimit, PerUserLimit *int64; IsActive bool }`. Konstanta `TypePercentage`, `TypeFixed`, `TypeFreeShipping`.
2. `type Error struct{ Code, Message string }` dengan `Error()`. Kode dan pesan Indonesia: `voucher_not_found` "Kode voucher tidak ditemukan"; `voucher_inactive` "Voucher tidak aktif"; `voucher_not_started` "Voucher belum berlaku"; `voucher_expired` "Voucher sudah kedaluwarsa"; `voucher_min_subtotal` "Belanja belum mencapai minimum untuk voucher ini"; `voucher_usage_limit` "Kuota voucher sudah habis"; `voucher_user_limit` "Anda sudah mencapai batas pemakaian voucher ini".
3. `func Validate(v Voucher, now time.Time, subtotal, usedTotal, usedByUser int64) *Error` dengan urutan cek: aktif → mulai → berakhir (`now > EndsAt` = expired; `now == EndsAt` masih berlaku) → minimum belanja (`subtotal < MinSubtotal`) → kuota total (`usedTotal >= *UsageLimit`) → kuota per user.
4. `func Compute(v Voucher, subtotal, shipping int64) (itemDiscount, shippingDiscount int64)`: percentage = `subtotal * Value / 100` (bagi bulat ke bawah; hitung dengan `math/big` atau pastikan tidak overflow), dibatasi `MaxDiscount` bila ada, lalu `min(.., subtotal)`; fixed = `min(Value, subtotal)`; free_shipping = `shipping` dibatasi `MaxDiscount` bila ada, `min(.., shipping)`. Hasil tidak pernah negatif.
5. `func NormalizeCode(s string) string` → `strings.ToUpper(strings.TrimSpace(s))`.
6. Table test: setiap kode error (7), batas `EndsAt` tepat, percentage 10% dari 123.456 = 12.345, `max_discount` memotong, fixed lebih besar dari subtotal dibatasi subtotal, free_shipping dibatasi ongkir dan `max_discount`, percentage 100 tidak melebihi subtotal, nilai besar (subtotal 9e12) tidak overflow.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test ./internal/voucher/...` → lulus
- `TestValidateErrorCodes`, `TestComputeAllTypes`, `TestComputeNeverExceeds`, `TestComputeNoOverflow` ada

## Selesai jika
- [ ] Tujuh kode error ada dan dites
- [ ] Diskon tidak pernah melebihi subtotal atau ongkir
- [ ] Commit: `feat(voucher): tambah validasi dan perhitungan diskon`

## Jebakan umum
- Urutan cek menentukan pesan yang dilihat user; ikuti urutan di atas.
- Semua jumlah `int64`; jangan memakai `float64` untuk persen.
