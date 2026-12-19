# T35: Order admin: daftar dan detail

**Fase:** 10 | **Bergantung pada:** T34 | **Perkiraan:** 60 menit

## Tujuan
Endpoint admin untuk melihat semua order dan detail lengkap termasuk sisa yang bisa direfund.

## File
- Buat: `backend/internal/httpapi/orders_admin.go`
- Buat: `backend/internal/httpapi/orders_admin_test.go`
- Ubah: `backend/internal/db/queries/orders.sql`
- Ubah: `backend/internal/order/view.go`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query `ListOrdersAdmin :many` dengan filter `status` (opsional), `q` (cocok id persis atau `customer_email ILIKE`), `limit`, `offset`; plus `CountOrdersAdmin`.
2. `GET /api/admin/orders?status=&q=&limit=&offset=` → `{items,total}` (id, status, customerEmail, total, createdAt). `status` tidak valid → 400.
3. `GET /api/admin/orders/{id}` → `OrderView` yang sama dengan pelanggan (tanpa pembatasan `user_id`) ditambah `customerEmail`, `customerName`, `userId`, `refundableAmount` (= total − refund `succeeded` − refund `pending`), `payment.provider`, `payment.reference`. Tidak ada → 404.
4. Test: filter status; pencarian email dan id; detail memuat `refundableAmount` benar dengan satu refund `pending` (insert langsung); 401/403.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 ./internal/httpapi/...` → lulus
- `TestAdminOrdersFilter`, `TestAdminOrderDetailRefundable` ada

## Selesai jika
- [ ] Dua endpoint GET order admin bekerja
- [ ] Hanya admin
- [ ] Commit: `feat(order): tambah daftar dan detail order admin`

## Jebakan umum
- `q` numerik dicocokkan sebagai id, jangan `ILIKE` ke kolom integer.
- Pakai ulang `OrderView`; jangan membuat struct kedua yang hampir sama.
