# T58: Store: halaman hasil pembayaran

**Fase:** 15 | **Bergantung pada:** T57 | **Perkiraan:** 45 menit

## Tujuan
Halaman hasil pembayaran yang memeriksa status pembayaran sampai berubah dari `pending`.

## File
- Buat: `web/store/src/pages/orders/[id]/result.astro`
- Buat: `web/store/src/components/PaymentStatus.svelte`
- Ubah: -

## Langkah
1. `result.astro`: `requireUser`; `PaymentStatus` (`client:load`) dengan prop `orderId`.
2. `PaymentStatus.svelte`: polling `GET /api/orders/{id}/payment` tiap 2 detik, maksimal 15 kali, berhenti saat status bukan `pending`. Tampilan: `paid` "Pembayaran berhasil" + link ke detail order; `pending` setelah polling habis "Menunggu pembayaran" + tombol "Bayar sekarang" (ke `redirectUrl` jika ada) + waktu kedaluwarsa; `failed`/`expired` "Pembayaran gagal/kedaluwarsa, pesanan dibatalkan" + link ke keranjang; 404 "Pesanan tidak ditemukan". Bersihkan interval saat komponen dilepas.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses
- Manual: klik Bayar/Gagal/Kedaluwarsa di halaman dummy → halaman hasil menampilkan status sesuai

## Selesai jika
- [ ] Halaman hasil pembayaran bekerja untuk ketiga status
- [ ] Polling berhenti
- [ ] Commit: `feat(store): tambah halaman hasil pembayaran`

## Jebakan umum
- Gunakan `$effect` dengan fungsi pembersih untuk interval.
- Jangan menandai pembayaran berhasil dari parameter URL; hanya dari API.
