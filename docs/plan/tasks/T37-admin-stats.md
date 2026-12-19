# T37: Statistik admin: grafik 6 bulan dan ringkasan dashboard

**Fase:** 10 | **Bergantung pada:** T36 | **Perkiraan:** 60 menit

## Tujuan
Endpoint grafik order enam bulan dan ringkasan dashboard (order dan produk terbaru, stok menipis, retur menunggu).

## File
- Buat: `backend/internal/db/queries/stats.sql`
- Buat: `backend/internal/httpapi/stats_admin.go`
- Buat: `backend/internal/httpapi/stats_admin_test.go`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query `OrdersChart :many`: untuk 6 bulan terakhir termasuk bulan ini (`generate_series(date_trunc('month', $1::timestamptz) - interval '5 months', date_trunc('month', $1), interval '1 month')` di-LEFT JOIN ke orders) menghasilkan `month` (`YYYY-MM`), `total` (jumlah order semua status), `successful` (status `paid`, `shipped`, `delivered`, `refunded`). Bulan tanpa order tetap muncul dengan 0. Parameter waktu memakai `Clock`.
2. `GET /api/admin/stats/orders-chart` → `{"items":[{"month":"2025-01","total":12,"successful":9}, ...]}` (selalu 6 elemen, urut naik).
3. `GET /api/admin/dashboard` → `{"recentOrders":[{id,status,total,customerEmail,createdAt}] (5),"recentProducts":[{id,name,minPrice,maxPrice,createdAt}] (5),"lowStock":{"threshold":5,"items":[...maks 10]},"pendingReturns":3}`; `pendingReturns` = jumlah `return_requests` berstatus `requested`, `shipped_back`, atau `received` (menunggu tindakan admin).
4. Test dengan jam disuntik: data di 3 bulan berbeda → 6 elemen dan hitungan benar; bulan kosong 0; `pendingReturns` menghitung tiga status itu saja (insert langsung); 401/403.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 ./internal/httpapi/...` → lulus
- `TestOrdersChartSixMonths`, `TestDashboardPendingReturns` ada

## Selesai jika
- [ ] Dua endpoint statistik bekerja
- [ ] Grafik selalu 6 bulan
- [ ] Commit: `feat(admin): tambah statistik grafik dan ringkasan dashboard`

## Jebakan umum
- Zona waktu: gunakan UTC secara konsisten untuk batas bulan dan catat di komentar.
- `generate_series` dengan `interval` butuh tipe `timestamptz` yang sama di kedua sisi.
