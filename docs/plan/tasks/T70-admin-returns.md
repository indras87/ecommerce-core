# T70: Admin: daftar dan detail retur

**Fase:** 16 | **Bergantung pada:** T69 | **Perkiraan:** 60 menit

## Tujuan
Daftar retur dengan filter status dan detail retur dengan foto dan saran refund.

## File
- Buat: `web/admin/src/pages/returns/index.astro`
- Buat: `web/admin/src/pages/returns/[id].astro`
- Ubah: -

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `returns/index.astro`: query `status` (select: semua, `requested`, `approved`, `shipped_back`, `received`, `refunded`, `rejected`, `cancelled`), `page`; `GET /api/admin/returns`; tabel id, order (link), email, status berlabel, alasan, tanggal.
3. `returns/[id].astro`: `GET /api/admin/returns/{id}`; tampilkan alasan, deskripsi, foto (grid dengan link buka di tab baru, `loading="lazy"`), item (nama, ukuran, warna, jumlah), catatan admin, kurir dan resi, riwayat waktu, ringkasan order (total, `refundableAmount`), dan `suggestedRefund`. Slot untuk `<ReturnActions client:load ... />` diisi di T71.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin check && pnpm --dir web/admin build && make check-guards` → sukses

## Selesai jika
- [ ] Daftar dan detail retur admin bekerja
- [ ] Foto dan saran refund tampil
- [ ] Commit: `feat(admin): tambah daftar dan detail retur`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
