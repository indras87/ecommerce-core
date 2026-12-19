# T61: Store: daftar, detail, batalkan, dan resi retur

**Fase:** 15 | **Bergantung pada:** T60 | **Perkiraan:** 60 menit

## Tujuan
Halaman daftar dan detail retur, tombol batalkan pengajuan, dan form resi pengiriman balik.

## File
- Buat: `web/store/src/pages/returns/index.astro`
- Buat: `web/store/src/pages/returns/[id].astro`
- Buat: `web/store/src/components/ReturnActions.svelte`
- Ubah: `web/store/src/lib/labels.ts`

## Langkah
1. `returns/index.astro`: `requireUser`; `GET /api/returns` dengan pagination; tabel id, order, status (label), tanggal.
2. `returns/[id].astro`: detail (alasan, deskripsi, foto, item, catatan admin, riwayat waktu per status, kurir dan resi jika ada). Pesan sesuai status: `approved` "Silakan kirim barang dan isi nomor resi", `rejected` menampilkan catatan, `received` "Menunggu refund", `refunded` "Dana dikembalikan".
3. `ReturnActions.svelte` (`client:load`, prop `id` dan `status`): jika `requested` → tombol "Batalkan pengajuan" dengan konfirmasi (`POST /api/returns/{id}/cancel`); jika `approved` → form kurir (2–50) dan nomor resi (3–50, huruf/angka/`-`) → `POST /api/returns/{id}/ship-back`; setelah sukses muat ulang halaman.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses
- Manual: ajukan retur, lihat di daftar, batalkan; untuk retur `approved` isi resi → status `shipped_back`

## Selesai jika
- [ ] Daftar, detail, batal dan resi retur bekerja
- [ ] Semua teks Indonesia
- [ ] Commit: `feat(store): tambah daftar dan detail retur pelanggan`

## Jebakan umum
- Jangan menampilkan tombol yang tidak valid untuk status saat ini.
- Foto ditampilkan dengan `loading="lazy"` dan dimensi tetap.
