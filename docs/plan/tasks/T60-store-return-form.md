# T60: Store: form pengajuan retur dengan foto

**Fase:** 15 | **Bergantung pada:** T59 | **Perkiraan:** 75 menit

## Tujuan
Halaman form retur: pilih item dan jumlah, alasan, deskripsi, unggah hingga 3 foto ke Cloudinary, lalu kirim.

## File
- Buat: `web/store/src/pages/orders/[id]/return.astro`
- Buat: `web/store/src/components/ReturnForm.svelte`
- Buat: `web/store/src/components/PhotoUploader.svelte`
- Buat: `web/store/src/lib/returnForm.ts`
- Buat: `web/store/src/lib/returnForm.test.ts`
- Ubah: -

## Langkah
1. `lib/returnForm.ts`: `validateReturn(input)` dengan aturan backend: minimal 1 item dengan jumlah 1..(dibeli − sudah diretur); `reason` salah satu dari `damaged`, `wrong_item`, `not_as_described`, `size_issue`, `other`; `description` 10–1000 karakter; `photoUrls` maks 3. Tulis `returnForm.test.ts` untuk tiap aturan.
2. `return.astro`: `requireUser`; ambil detail order; jika `returnEligible` bukan true → tampilkan alasan dan link kembali (jangan render form). Kirim `items` order ke `ReturnForm` (`client:load`).
3. `PhotoUploader.svelte`: input file `accept="image/*"`, maksimal 3, pratinjau, hapus; unggah dengan `uploadToCloudinary` (cloud name dan preset dari `PUBLIC_CLOUDINARY_CLOUD_NAME`, `PUBLIC_CLOUDINARY_UPLOAD_PRESET`); tampilkan status unggah dan error.
4. `ReturnForm.svelte`: checkbox per item + jumlah, select alasan (label Indonesia), textarea deskripsi dengan penghitung karakter, `PhotoUploader`, tombol "Kirim pengajuan" → `POST /api/orders/{id}/returns`; sukses → arahkan ke `/returns/{id}`; tampilkan pesan error API (`return_window_closed`, `return_already_active`, `return_quantity_exceeds`) dengan teks Indonesia.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store test` → lulus
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses

## Selesai jika
- [ ] Form retur lengkap dengan unggah foto
- [ ] Validasi sisi client sama dengan backend
- [ ] Commit: `feat(store): tambah form pengajuan retur dengan foto`

## Jebakan umum
- Unggah foto selesai dulu sebelum tombol kirim aktif.
- Preset unsigned dibatasi di dashboard Cloudinary (lihat PLAN.md bagian 13), jangan menaruh API secret di frontend.
