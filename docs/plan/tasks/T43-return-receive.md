# T43: Retur admin: tandai diterima dengan restock

**Fase:** 12 | **Bergantung pada:** T42 | **Perkiraan:** 75 menit

## Tujuan
Admin menandai barang retur diterima dan memilih restock per item; stok kembali tepat sekali.

## File
- Buat: `backend/internal/returns/receive.go`
- Buat: `backend/internal/returns/receive_test.go`
- Ubah: `backend/internal/httpapi/returns_admin.go`
- Ubah: `backend/internal/httpapi/returns_admin_test.go`
- Ubah: `backend/internal/db/queries/returns.sql`

## Langkah
1. `Receive(ctx, id int64, decisions []Decision{ReturnItemID int64; Restock bool}, adminID string) error` dalam satu `db.WithTx`: kunci order lalu baris retur (urut: order → retur → varian id naik); status harus `shipped_back` (selain itu 409 `invalid_return_state`); `decisions` harus mencakup SEMUA item retur tepat satu kali (`422 decisions_incomplete`). Untuk item `Restock == true`: `quantity ≤ order_items.quantity − restocked_qty` (`422 restock_exceeds`), `inventory.ApplyAll(+qty, ReasonReturnRestock, OrderID, ReturnRequestID)` dan `AddRestockedQty`; simpan `return_request_items.restock`. Set status `received` + `received_at`. Event `return_received` (dan `stock_restocked` bila ada). Email `ReturnReceived` setelah commit.
2. `POST /api/admin/returns/{id}/receive` body `{"items":[{"returnItemId":7,"restock":true}]}` → 200 `{"id":4,"status":"received"}`.
3. Tests: restock true → stok naik sebesar jumlah dan movement `return_restock` memuat `returnRequestId`; restock false → stok tidak berubah; dua request `receive` bersamaan → satu 200, satu 409 dan stok naik SEKALI; dari status `approved` → 409; keputusan tidak lengkap 422; `restocked_qty` tidak pernah melebihi `quantity` (juga bila sebelumnya ada refund dengan restock pada item yang sama).

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/returns/... ./internal/httpapi/...` → lulus
- `TestReceiveRestocksOnce`, `TestReceiveConcurrent`, `TestReceiveDecisionsComplete` ada

## Selesai jika
- [ ] Restock retur tepat sekali
- [ ] Endpoint receive bekerja
- [ ] Commit: `feat(returns): tambah penerimaan barang retur dengan restock`

## Jebakan umum
- Restock dilakukan saat `received`, bukan saat refund; refund dari retur tidak me-restock lagi.
- `restocked_qty` dibagi dua sumber (refund dan retur); pakai kolom yang sama.
