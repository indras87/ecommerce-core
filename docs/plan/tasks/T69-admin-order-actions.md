# T69: Admin: buat pengiriman, simulasi, refund, batalkan & refund

**Fase:** 16 | **Bergantung pada:** T68 | **Perkiraan:** 90 menit

## Tujuan
Komponen tindakan pada detail order: "Buat pengiriman", "Simulasikan status berikutnya" (khusus dummy), form refund (jumlah, alasan, item restock) dan "Batalkan & refund".

## File
- Buat: `web/admin/src/components/OrderActions.svelte`
- Buat: `web/admin/src/components/RefundForm.svelte`
- Buat: `web/admin/src/lib/refundForm.ts`
- Buat: `web/admin/src/lib/refundForm.test.ts`
- Ubah: `web/admin/src/pages/orders/[id].astro`

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `lib/refundForm.ts`: `validateRefund(input, order)`: `amount` 1..`refundableAmount`; `reason` 3–500; tiap restock `quantity` 1..(`quantity − restockedQty`). Tulis test untuk batas.
3. `OrderActions.svelte` (props: `order`, `showSimulate`): jika status `paid` dan belum ada pengiriman → "Buat pengiriman" (`POST /api/admin/orders/{id}/shipment`); jika ada pengiriman belum `delivered` dan `showSimulate` → "Simulasikan status berikutnya" (`POST .../shipment/simulate-next`); jika status `paid`, `shipped` atau `delivered` dan `refundableAmount > 0` → tombol buka `RefundForm`; jika status `paid` → "Batalkan & refund" dengan konfirmasi dan alasan (`POST /api/admin/orders/{id}/cancel-refund`). Muat ulang setelah sukses; tampilkan pesan error API.
4. `showSimulate` diisi dari env admin `PUBLIC_SHIPPING_SIMULATION=true` (opsional; default false). Jika route backend tidak ada, API mengembalikan 404 dan UI menampilkan pesan.
5. `RefundForm.svelte`: input jumlah (default sisa), alasan, daftar item dengan input jumlah restock; `POST /api/admin/orders/{id}/refunds` dengan `restockItems` hanya untuk item yang diisi > 0.
6. Sisipkan `<OrderActions />` di `orders/[id].astro`.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin test && pnpm --dir web/admin check && pnpm --dir web/admin build && make check-guards` → sukses
- Manual: order `paid` → Buat pengiriman → Simulasikan sampai `delivered` → refund sebagian dengan restock → stok naik

## Selesai jika
- [ ] Semua tindakan order admin tersedia
- [ ] Batas refund divalidasi di UI dan backend
- [ ] Commit: `feat(admin): tambah tindakan pengiriman dan refund pada order`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
