# T57: Store: halaman checkout (alamat, ongkir, voucher, bayar)

**Fase:** 15 | **Bergantung pada:** T56 | **Perkiraan:** 90 menit

## Tujuan
Halaman checkout lengkap: alamat Indonesia, pilih ongkir, pratinjau voucher, ringkasan total, dan tombol bayar yang mengalihkan ke URL pembayaran.

## File
- Buat: `web/store/src/pages/checkout.astro`
- Buat: `web/store/src/components/CheckoutForm.svelte`
- Buat: `web/store/src/lib/address.ts`
- Buat: `web/store/src/lib/address.test.ts`
- Ubah: -

## Langkah
1. `lib/address.ts`: `validateAddress(a): Record<string,string>` dengan aturan yang SAMA dengan backend: `recipientName` 2–100; `phone` hanya digit, 9–15 digit, diawali `0` atau `62`; `address` 5–255; `district`, `city`, `province` 2–100; `postalCode` tepat 5 digit. Tulis `address.test.ts` (valid; telepon `12345`; telepon `+62...` ditolak; kode pos 4 digit).
2. `checkout.astro`: `requireUser`; render `CheckoutForm` (`client:load`).
3. `CheckoutForm.svelte`: (1) baca keranjang; kosong → arahkan ke `/cart`; (2) form alamat dengan validasi per field; (3) tombol "Cek ongkir" → `POST /api/shipping/rates` lalu daftar tarif (radio) — ubah alamat/isi keranjang mengosongkan pilihan; (4) input voucher dengan tombol "Pakai" → `POST /api/vouchers/check` (kirim `shippingCost` tarif terpilih); tampilkan potongan atau pesan error dari API (kode `voucher_*`); (5) ringkasan: subtotal, diskon barang, ongkir, diskon ongkir, total (hitung hanya untuk tampilan); (6) tombol "Bayar" → `POST /api/checkout`; sukses → `clearCart()` lalu `window.location.href = payment.redirectUrl`; `409 out_of_stock` → tampilkan daftar varian yang kurang dan arahkan kembali ke keranjang; error lain → pesan. Cegah klik ganda (disabled saat loading).
4. Semua panggilan memakai `clientApi` dengan token Clerk.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store test` → lulus
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses
- Manual: checkout satu produk tanpa dan dengan voucher `HEMAT10` → redirect ke halaman bayar dummy

## Selesai jika
- [ ] Checkout dari alamat sampai redirect bekerja
- [ ] Validasi alamat identik dengan backend
- [ ] Commit: `feat(store): tambah halaman checkout`

## Jebakan umum
- Total di UI hanya tampilan; angka final dari server.
- Kosongkan keranjang hanya setelah checkout sukses (201).
