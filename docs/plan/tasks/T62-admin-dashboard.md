# T62: Admin: dashboard dengan grafik

**Fase:** 16 | **Bergantung pada:** T61 | **Perkiraan:** 75 menit

## Tujuan
Dashboard: grafik order 6 bulan (chart.js), order dan produk terbaru, varian stok menipis, dan jumlah retur menunggu tindakan.

## File
- Buat: `web/admin/src/components/OrdersChart.svelte`
- Buat: `web/admin/src/components/StatCard.astro`
- Buat: `web/admin/src/lib/labels.ts`
- Ubah: `web/admin/src/pages/index.astro`

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `index.astro`: ambil paralel (`Promise.all`) `GET /api/admin/dashboard` dan `GET /api/admin/stats/orders-chart` lewat `serverApi`. Kartu: retur menunggu (link `/returns?status=requested`), jumlah varian stok menipis (link `/stock?low=1`). Dua tabel: 5 order terbaru (link ke `/orders/{id}`) dan 5 produk terbaru dengan rentang harga. Daftar stok menipis (maksimal 10) dengan SKU dan stok.
3. `OrdersChart.svelte` (`client:load`): `chart.js` bar/line dua dataset (Total, Berhasil) dari prop `points`; buat chart di `$effect` dan `destroy()` saat dibersihkan. Import hanya yang dipakai: `import { Chart, BarController, BarElement, CategoryScale, LinearScale, Legend, Tooltip } from "chart.js"; Chart.register(...)`.
4. `lib/labels.ts`: label Indonesia status order, pembayaran, refund, retur (salin pola store).

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin check && pnpm --dir web/admin build && make check-guards` → sukses
- Manual: dashboard menampilkan grafik 6 bulan dan kartu retur

## Selesai jika
- [ ] Dashboard menampilkan semua bagian
- [ ] Penjaga admin aktif
- [ ] Commit: `feat(admin): tambah dashboard`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
