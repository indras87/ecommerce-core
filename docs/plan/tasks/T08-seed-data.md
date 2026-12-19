# T08: Seed data contoh (`cmd/seed`)

**Fase:** 1 | **Bergantung pada:** T07 | **Perkiraan:** 60 menit

## Tujuan
Membuat `cmd/seed` yang mengisi kategori, produk contoh dengan varian dan tiga voucher, aman dijalankan berulang.

## File
- Buat: `backend/cmd/seed/main.go`
- Buat: `backend/cmd/seed/seed_test.go`
- Ubah: -

## Langkah
1. `main.go`: baca `DATABASE_URL`, jalankan `db.Migrate`, lalu `seed(ctx, pool)`. Seluruh seed berjalan dalam satu `db.WithTx`.
2. Idempotensi: kategori dengan `ON CONFLICT (slug) DO NOTHING`; produk di-skip jika `slug` sudah ada; varian dengan `ON CONFLICT (sku) DO NOTHING`; voucher dengan `ON CONFLICT (code) DO NOTHING`. Untuk varian baru, catat `inventory_movements` alasan `initial` dengan delta = stok awal.
3. Isi minimal: kategori `kaos`, `celana`, `sepatu`, `aksesoris`. Minimal 6 produk (gambar `https://placehold.co/600x600?text=<nama>`). Satu produk (misal Kaos Polos) dengan ukuran `m`,`l`,`xl` × warna `black`,`white` di mana `xl` lebih mahal Rp20.000 dari `m`/`l` (misal 99.000/99.000/119.000). Satu varian berstok `0`, satu varian berstok `1`, sisanya 10–50. `weight_grams` 100–1200.
4. Voucher: `HEMAT10` (percentage 10, `max_discount` 50000), `POTONG25K` (fixed 25000, `min_subtotal` 100000), `ONGKIRGRATIS` (free_shipping, value 0, `max_discount` 20000). Ketiganya aktif, `starts_at` = kemarin, `ends_at` = +1 tahun, tanpa batas kuota.
5. Tulis `seed_test.go`: panggil `seed` dua kali pada database test → jumlah baris sama setelah kedua kali; ada produk dengan `MIN(price) < MAX(price)`; ada varian stok 0 dan stok 1; tiga voucher ada.
6. Pastikan `make seed` bekerja (Makefile dari T01).

## Kode acuan
Pola idempotensi produk:
```sql
INSERT INTO products (...) VALUES (...) ON CONFLICT (slug) DO NOTHING RETURNING id;
```
Jika `RETURNING` tidak mengembalikan baris, produk sudah ada → lewati varian-variannya.

## Verifikasi
- `make up && make seed && make seed` → dua kali jalan tanpa error
- `psql ... -c 'select code from vouchers'` → tiga kode
- `cd backend && go test -p 1 ./cmd/seed/...` → lulus

## Selesai jika
- [ ] Seed idempotent
- [ ] Contoh harga varian berbeda, stok 0 dan stok 1 tersedia
- [ ] Commit: `feat(seed): tambah data contoh kategori, produk dan voucher`

## Jebakan umum
- `weight_grams` wajib terisi (> 0) di produk seed.
- Seed produksi tidak boleh dijalankan otomatis; hanya lewat `make seed`.
