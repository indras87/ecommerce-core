# T19: Penyesuaian stok manual

**Fase:** 4 | **Bergantung pada:** T18 | **Perkiraan:** 45 menit

## Tujuan
Endpoint admin untuk menyesuaikan stok varian dengan catatan wajib.

## File
- Buat: `backend/internal/inventory/adjust.go`
- Buat: `backend/internal/inventory/adjust_test.go`
- Ubah: `backend/internal/httpapi/inventory_admin.go`
- Ubah: `backend/internal/httpapi/inventory_admin_test.go`

## Langkah
1. `adjust.go`: `func Adjust(ctx, pool, variantID, delta int, note, adminID string) (newStock int32, err error)` → `db.WithTx` + `Apply` alasan `ReasonAdjustment`. `delta != 0`, `|delta| <= 100000`, `note` 3–255 karakter.
2. `POST /api/admin/inventory/variants/{id}/adjust` body `{"delta":-3,"note":"Barang rusak di gudang"}` → 200 `{"variantId":1,"stock":17}`. Stok akan negatif → `409 insufficient_stock`; varian tidak ada → 404. `adminID` dari principal.
3. Test: tambah dan kurangi; kurangi melebihi stok → 409 dan stok tidak berubah; catatan pendek → 400; movement tercatat dengan `adminUserId`; dua penyesuaian `-1` bersamaan pada stok 1 → tepat satu sukses.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/inventory/... ./internal/httpapi/...` → lulus
- `TestAdjustConcurrent` ada

## Selesai jika
- [ ] Endpoint adjust bekerja dan tercatat
- [ ] Tidak ada stok negatif
- [ ] Commit: `feat(inventory): tambah penyesuaian stok admin`

## Jebakan umum
- Pakai `Apply` yang sama dengan checkout; jangan menulis `UPDATE` stok baru.
- Pesan error 409 harus berbahasa Indonesia: `stok tidak mencukupi`.
