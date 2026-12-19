# T14: Produk admin: tambah, daftar dan detail

**Fase:** 3 | **Bergantung pada:** T13 | **Perkiraan:** 90 menit

## Tujuan
Admin dapat membuat produk beserta varian (SKU, harga, stok awal), melihat daftar dan detail produk (termasuk yang tanpa varian).

## File
- Buat: `backend/internal/db/queries/products.sql`
- Buat: `backend/internal/catalog/product.go`
- Buat: `backend/internal/catalog/product_test.go`
- Buat: `backend/internal/httpapi/products_admin.go`
- Buat: `backend/internal/httpapi/products_admin_test.go`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query: `InsertProduct :one`, `InsertVariant :one`, `GetProduct :one` (+join kategori), `ListVariantsByProduct :many`, `ListAdminProducts :many` (filter `search`, `category`, `limit`, `offset`, dengan `COUNT(*) OVER()` atau query `CountAdminProducts`), `ProductSlugExists :one`.
2. `catalog/product.go`: `ProductInput` dan `VariantInput` dengan `Validate()`. Aturan produk: `name` 1–120; `shortDescription` 1–60; `description` 1–5000; `categorySlug` ada; `weightGrams` 1–100000; `images` map warna→URL `https://`, setiap warna yang dipakai varian harus punya gambar (kode `422 image_required`). Aturan varian: `sku` 1–64 `^[A-Za-z0-9._-]+$`; `size` salah satu dari daftar ukuran; `color` salah satu dari daftar warna (daftar di PLAN.md bagian 4); `price` 1–100000000; `stock` 0–100000. Minimal 1 varian dan maksimal 100; kombinasi `(size,color)` tidak boleh ganda dalam satu request (400).
3. `CreateProduct(ctx, in)`: dalam `db.WithTx`: buat slug dari nama (`slugify` huruf kecil, spasi→`-`, buang karakter lain; jika sudah ada tambahkan `-2`, `-3`, ...), insert produk, insert tiap varian, dan untuk varian dengan `stock > 0` panggil `inventory.Apply`-setara: karena stok awal ikut di `INSERT`, catat `InsertMovement` dengan alasan `initial` dan `stock_after = stock`. SKU ganda → `409 sku_taken`.
4. Endpoint (admin): `POST /api/admin/products` → 201 detail produk; `GET /api/admin/products?search=&category=&limit=&offset=` → `{items,total}` (item: id, name, slug, categorySlug, minPrice, maxPrice (null jika tanpa varian), variantCount, totalStock, createdAt); `GET /api/admin/products/{id}` → detail lengkap dengan `variants`.
5. Test: buat produk dengan 2 varian harga berbeda → detail menampilkan harga masing-masing dan 2 movement `initial`; SKU ganda 409; warna tanpa gambar 422; `size` tidak valid 400; kombinasi ganda 400; tanpa token 401; user 403; produk tanpa varian muncul di daftar admin.

## Kode acuan
Contoh body `POST /api/admin/products`:
```json
{"name":"Kaos Polos","shortDescription":"Kaos katun nyaman","description":"Kaos katun 30s...","categorySlug":"kaos","weightGrams":200,
 "images":{"black":"https://res.cloudinary.com/demo/image/upload/a.jpg","white":"https://res.cloudinary.com/demo/image/upload/b.jpg"},
 "variants":[{"sku":"KP-M-BLK","size":"m","color":"black","price":99000,"stock":20},{"sku":"KP-XL-BLK","size":"xl","color":"black","price":119000,"stock":10}]}
```
Respons 201:
```json
{"id":1,"name":"Kaos Polos","slug":"kaos-polos","shortDescription":"Kaos katun nyaman","description":"...","categorySlug":"kaos","weightGrams":200,"images":{"black":"https://..."},
 "minPrice":99000,"maxPrice":119000,"variants":[{"id":1,"sku":"KP-M-BLK","size":"m","color":"black","price":99000,"stock":20}],"createdAt":"2025-01-01T00:00:00Z"}
```

## Verifikasi
- `cd backend && go test -p 1 ./internal/catalog/... ./internal/httpapi/...` → lulus
- `TestCreateProductWithVariants`, `TestCreateProductDuplicateSKU`, `TestCreateProductRequiresAdmin` ada

## Selesai jika
- [ ] Tiga endpoint admin produk bekerja
- [ ] Stok awal tercatat sebagai movement `initial`
- [ ] Commit: `feat(catalog): tambah pembuatan dan daftar produk admin`

## Jebakan umum
- Daftar `sizes` dan `colors` harus satu sumber (konstanta di `catalog/options.go`), jangan diulang di handler.
- `price` di JSON adalah angka rupiah penuh (int64), bukan string.
