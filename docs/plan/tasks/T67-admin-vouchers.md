# T67: Admin: kelola voucher

**Fase:** 16 | **Bergantung pada:** T66 | **Perkiraan:** 75 menit

## Tujuan
Daftar voucher dengan jumlah pemakaian, form tambah dan ubah, dan hapus.

## File
- Buat: `web/admin/src/pages/vouchers/index.astro`
- Buat: `web/admin/src/pages/vouchers/new.astro`
- Buat: `web/admin/src/pages/vouchers/[id].astro`
- Buat: `web/admin/src/components/VoucherForm.svelte`
- Buat: `web/admin/src/lib/voucherForm.ts`
- Buat: `web/admin/src/lib/voucherForm.test.ts`
- Ubah: -

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `lib/voucherForm.ts`: `validateVoucher(input)` dengan aturan backend (kode 3–32 `[A-Za-z0-9_-]`; percentage `value` 1–100; fixed `value` 1–100000000; free_shipping `value` 0; `maxDiscount` hanya percentage/free_shipping; `startsAt < endsAt`; limit >= 1). Tulis test.
3. `vouchers/index.astro`: `GET /api/admin/vouchers` dengan pagination; kolom kode, tipe berlabel, nilai (persen/rupiah), minimum belanja, periode, pemakaian (`usedCount` / `usageLimit` atau ∞), status aktif; aksi Ubah dan Hapus (`DeleteButton`, error `voucher_in_use` → saran nonaktifkan).
4. `VoucherForm.svelte` untuk `new.astro` (POST) dan `[id].astro` (PUT; kode tidak bisa diubah). Field input tanggal dikonversi ke ISO UTC.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin test && pnpm --dir web/admin check && make check-guards` → sukses

## Selesai jika
- [ ] CRUD voucher dengan jumlah pemakaian bekerja
- [ ] Validasi form identik dengan backend
- [ ] Commit: `feat(admin): tambah kelola voucher`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
