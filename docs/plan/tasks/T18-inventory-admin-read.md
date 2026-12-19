# T18: Stok admin: daftar varian, stok menipis, riwayat

**Fase:** 4 | **Bergantung pada:** T17 | **Perkiraan:** 60 menit

## Tujuan
Endpoint admin untuk melihat stok per varian, varian stok menipis, dan riwayat pergerakan stok.

## File
- Buat: `backend/internal/db/queries/inventory_admin.sql`
- Buat: `backend/internal/httpapi/inventory_admin.go`
- Buat: `backend/internal/httpapi/inventory_admin_test.go`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `backend/internal/httpapi/respond.go`

## Langkah
1. Tambahkan `LowStockThreshold int` ke `Deps`.
2. `GET /api/admin/inventory/variants?search=&limit=&offset=` → `{items,total}`; item: `variantId, productId, productName, sku, size, color, price, stock`. `search` mencocokkan nama produk atau SKU.
3. `GET /api/admin/inventory/low-stock` → `{items,total}` varian dengan `stock <= LowStockThreshold` urut stok naik; field sama dengan di atas plus `threshold` pada level atas respons (`{"threshold":5,"items":[...],"total":N}`).
4. `GET /api/admin/inventory/movements?variantId=&limit=&offset=` → `{items,total}`; item: `id, variantId, sku, delta, reason, stockAfter, orderId, returnRequestId, adminUserId, note, createdAt` urut terbaru dulu. `variantId` opsional.
5. Test: varian stok 5 muncul di low-stock (batas inklusif) dan stok 6 tidak; movement difilter per varian; 401/403.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 ./internal/httpapi/...` → lulus
- `TestLowStockInclusiveThreshold`, `TestMovementsFilter` ada

## Selesai jika
- [ ] Tiga endpoint GET stok admin bekerja
- [ ] Batas stok menipis dari env `LOW_STOCK_THRESHOLD`
- [ ] Commit: `feat(inventory): tambah daftar stok, stok menipis dan riwayat pergerakan`

## Jebakan umum
- Batas `<=` bukan `<`.
- `orderId`/`returnRequestId` bisa null; gunakan pointer di struct respons.
