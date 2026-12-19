# T42: Retur admin: daftar, detail, setujui, tolak, saran refund

**Fase:** 12 | **Bergantung pada:** T41 | **Perkiraan:** 90 menit

## Tujuan
Admin melihat daftar dan detail retur (dengan saran jumlah refund pro-rata), menyetujui atau menolak dengan catatan.

## File
- Buat: `backend/internal/returns/suggest.go`
- Buat: `backend/internal/returns/suggest_test.go`
- Buat: `backend/internal/returns/review.go`
- Buat: `backend/internal/httpapi/returns_admin.go`
- Buat: `backend/internal/httpapi/returns_admin_test.go`
- Ubah: `backend/internal/db/queries/returns.sql`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. `suggest.go`: `func SuggestRefund(subtotal, itemDiscount int64, items []Line{UnitPrice int64; Quantity int}, remaining int64) int64`: untuk tiap baris `floor(UnitPrice × Quantity × (subtotal − itemDiscount) / subtotal)` memakai `math/big` agar tidak overflow; jumlahkan; batasi hasil dengan `remaining` (sisa yang bisa direfund) dan minimal 0. Ongkir tidak ikut. `subtotal == 0` → 0.
2. `review.go`: `Approve(ctx, id, note, adminID)` (dari `requested`, catatan opsional maks 500) dan `Reject(ctx, id, note, adminID)` (catatan WAJIB 3–500). Transaksi dengan lock baris retur; event `return_approved`/`return_rejected`; email `ReturnApproved`/`ReturnRejected` setelah commit.
3. Endpoint: `GET /api/admin/returns?status=&limit&offset` → `{items,total}` (id, orderId, customerEmail, status, reason, createdAt; `status` tidak valid → 400). `GET /api/admin/returns/{id}` → detail seperti sisi pelanggan plus `customerEmail`, `order{total,subtotal,itemDiscount,refundableAmount}`, `suggestedRefund`. `POST /api/admin/returns/{id}/approve` body `{"note":"Silakan kirim barang"}` (note opsional). `POST /api/admin/returns/{id}/reject` body `{"note":"Foto tidak sesuai"}` (wajib).
4. Test `suggest_test.go`: order tanpa voucher (3 item, 2 diretur → harga×2); dengan diskon barang 10% → pro-rata dibulatkan ke bawah (contoh: subtotal 199.000, diskon 19.900, retur 1 item Rp99.000 → floor(99000×179100/199000)=89.100 (hitung ulang di test)); dibatasi `remaining`; tanpa overflow untuk nilai besar. Test endpoint: filter status; approve dari `requested`; approve dari `approved` → 409; reject tanpa catatan → 400; 401/403; email terkirim.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/returns/... ./internal/httpapi/...` → lulus
- `TestSuggestRefundProRata`, `TestSuggestRefundCappedByRemaining`, `TestRejectRequiresNote` ada

## Selesai jika
- [ ] Empat endpoint review retur bekerja
- [ ] Saran refund pro-rata benar
- [ ] Commit: `feat(returns): tambah review admin dan saran refund pro-rata`

## Jebakan umum
- Gunakan pembagian bulat ke bawah di akhir (kalikan dulu, bagi terakhir).
- Ongkir tidak masuk perhitungan saran.
