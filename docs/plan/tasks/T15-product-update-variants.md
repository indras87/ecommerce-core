# T15: Produk admin: ubah, hapus, dan CRUD varian

**Fase:** 3 | **Bergantung pada:** T14 | **Perkiraan:** 75 menit

## Tujuan
Melengkapi pengelolaan produk: ubah/hapus produk, tambah, ubah harga/SKU, dan hapus varian.

## File
- Buat: `backend/internal/catalog/variant.go`
- Buat: `backend/internal/catalog/variant_test.go`
- Ubah: `backend/internal/db/queries/products.sql`
- Ubah: `backend/internal/catalog/product.go`
- Ubah: `backend/internal/httpapi/products_admin.go`
- Ubah: `backend/internal/httpapi/products_admin_test.go`

## Langkah
1. Query tambahan: `UpdateProduct :one`, `DeleteProduct :execrows`, `UpdateVariant :one` (hanya `sku`, `price`), `DeleteVariant :execrows`, `GetVariant :one`, `CountVariantsByProductColor`.
2. `PUT /api/admin/products/{id}` body = field produk tanpa `variants` (`name`, `shortDescription`, `description`, `categorySlug`, `weightGrams`, `images`). Slug tidak berubah. `images` baru harus tetap mencakup semua warna varian yang ada (`422 image_required`). `DELETE /api/admin/products/{id}` → 204 (varian ikut terhapus; `order_items.variant_id` menjadi NULL karena `ON DELETE SET NULL`).
3. `POST /api/admin/products/{id}/variants` body `{sku,size,color,price,stock}` → 201; membuat movement `initial` jika `stock > 0`; kombinasi `(size,color)` sudah ada → `409 variant_exists`; warna tanpa gambar → 422.
4. `PUT /api/admin/variants/{id}` body `{sku, price}` saja (stok hanya berubah lewat penyesuaian, lihat T19; ukuran/warna tidak bisa diubah). `DELETE /api/admin/variants/{id}` → 204.
5. Test: ubah harga varian → `minPrice` produk ikut berubah di detail admin; hapus varian yang sudah dipesan (buat order dengan SQL langsung) → `order_items.variant_id` NULL dan snapshot utuh; PUT dengan `stock` di body ditolak (`DisallowUnknownFields`); 404 untuk id tak ada; 401/403.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 ./internal/catalog/... ./internal/httpapi/...` → lulus
- `TestDeleteVariantKeepsOrderSnapshot`, `TestUpdateVariantPriceChangesMinPrice`, `TestAddVariantDuplicate` ada

## Selesai jika
- [ ] Lima endpoint (PUT/DELETE produk, POST varian, PUT/DELETE varian) bekerja
- [ ] Menghapus varian yang pernah dipesan tidak merusak order
- [ ] Commit: `feat(catalog): tambah ubah/hapus produk dan CRUD varian`

## Jebakan umum
- Menghapus varian yang tersisa membuat produk tidak tampil di store; ini disengaja.
- Harga item order lama TIDAK berubah ketika harga varian diubah (snapshot).
