# T44: Retur admin: buat refund dari retur

**Fase:** 12 | **Bergantung pada:** T43 | **Perkiraan:** 60 menit

## Tujuan
Admin membuat refund dari retur `received` dengan saran jumlah; retur menjadi `refunded` saat refund `succeeded`.

## File
- Buat: `backend/internal/returns/refund.go`
- Buat: `backend/internal/returns/refund_test.go`
- Ubah: `backend/internal/httpapi/returns_admin.go`
- Ubah: `backend/internal/httpapi/returns_admin_test.go`

## Langkah
1. `POST /api/admin/returns/{id}/refund` body `{"amount":89100,"reason":"Retur disetujui"}`; `amount` opsional (default = saran dari T42), `reason` opsional (default "Retur #<id>"). Panggil `refund.Service.Create` dengan `ReturnRequestID`, tanpa `Restock`. Status retur harus `received` (409 `invalid_return_state`). `amount` melebihi sisa → 422 `refund_exceeds_remaining`. Respons 201 refund seperti di T39.
2. Jika provider mengembalikan `pending`, retur tetap `received` sampai notifikasi `succeeded` (ditangani `Finalize`).
3. Tests: alur penuh dengan `payment.Fake`: ajukan → setujui → resi → terima (restock) → refund default = saran → retur `refunded`, order `refunded` hanya jika total sama (selain itu tetap `delivered`), email `ReturnRefunded`; refund `pending` → retur tetap `received`, setelah `Finalize` menjadi `refunded`; refund dua kali untuk retur yang sama → 409; jumlah di luar batas → 422; provider gagal → retur tetap `received` dan boleh dicoba lagi; stok TIDAK bertambah lagi oleh refund.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/returns/... ./internal/refund/... ./internal/httpapi/...` → lulus
- `TestReturnFullFlow`, `TestReturnRefundPendingThenFinalize`, `TestReturnRefundDoesNotRestockAgain` ada

## Selesai jika
- [ ] Endpoint refund dari retur bekerja
- [ ] Alur retur penuh teruji dari pengajuan sampai `refunded`
- [ ] Commit: `feat(returns): tambah refund dari retur`

## Jebakan umum
- Retur baru berstatus `refunded` setelah refund `succeeded`; jangan mengubahnya saat refund masih `pending`.
- Setelah refund gagal, retur boleh membuat refund baru; refund `failed` tidak mengurangi sisa.
