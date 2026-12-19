# T71: Admin: setujui, tolak, tandai diterima, refund dari retur

**Fase:** 16 | **Bergantung pada:** T70 | **Perkiraan:** 75 menit

## Tujuan
Komponen tindakan retur: setujui (catatan opsional), tolak (catatan wajib), tandai diterima dengan restock per item, dan buat refund dengan saran jumlah.

## File
- Buat: `web/admin/src/components/ReturnActions.svelte`
- Ubah: `web/admin/src/pages/returns/[id].astro`

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `ReturnActions.svelte` (props `returnRequest`, `suggestedRefund`, `refundable`): status `requested` → tombol Setujui (`POST /api/admin/returns/{id}/approve`, catatan opsional) dan Tolak (`.../reject`, catatan wajib min 3 karakter); status `shipped_back` → form "Tandai diterima" dengan checkbox restock per item (`POST .../receive` body `{items:[{returnItemId, restock}]}`; semua item wajib ada); status `received` → form refund dengan jumlah awal = `suggestedRefund` (boleh diubah, batas `refundable`) dan alasan (`POST .../refund`). Status lain: tidak ada tombol, hanya info.
3. Tampilkan pesan error API (`invalid_return_state`, `refund_exceeds_remaining`, `decisions_incomplete`) dengan teks Indonesia. Muat ulang halaman setelah sukses.
4. Sisipkan komponen di `returns/[id].astro`.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin check && pnpm --dir web/admin build && make check-guards` → sukses
- Manual: ikuti skenario retur di PLAN.md bagian 15 sampai retur `refunded`

## Selesai jika
- [ ] Semua tindakan retur admin tersedia
- [ ] Saran refund menjadi nilai awal form
- [ ] Commit: `feat(admin): tambah tindakan review, penerimaan dan refund retur`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
