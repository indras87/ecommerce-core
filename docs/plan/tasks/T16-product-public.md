# T16: Produk publik: daftar dan detail

**Fase:** 3 | **Bergantung pada:** T15 | **Perkiraan:** 75 menit

## Tujuan
Endpoint publik daftar produk (filter, cari, sort, pagination, `minPrice`/`maxPrice`) dan detail produk dengan varian.

## File
- Buat: `backend/internal/httpapi/products_public.go`
- Buat: `backend/internal/httpapi/products_public_test.go`
- Ubah: `backend/internal/db/queries/products.sql`
- Ubah: `backend/internal/catalog/product.go`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query `ListPublicProducts :many`: `SELECT p.*, c.slug AS category_slug, MIN(v.price) AS min_price, MAX(v.price) AS max_price FROM products p JOIN product_variants v ON v.product_id = p.id JOIN categories c ON c.id = p.category_id WHERE (@category::text = '' OR c.slug = @category) AND (@search::text = '' OR p.name ILIKE '%' || @search || '%' OR p.short_description ILIKE '%' || @search || '%') GROUP BY p.id, c.slug ORDER BY CASE WHEN @sort = 'price_asc' THEN MIN(v.price) END ASC, CASE WHEN @sort = 'price_desc' THEN MIN(v.price) END DESC, CASE WHEN @sort = 'oldest' THEN p.created_at END ASC, p.created_at DESC LIMIT @lim OFFSET @off`. `JOIN` (bukan `LEFT JOIN`) membuat produk tanpa varian otomatis tidak tampil. Tambah `CountPublicProducts :one` dengan filter sama.
2. Escape karakter `%` dan `_` pada `search` sebelum dipakai di `ILIKE` (ganti dengan `\%`, `\_`).
3. `GET /api/products?category=&search=&sort=newest|oldest|price_asc|price_desc&limit=&offset=` → `{items,total}`; sort tidak valid → 400. Item: `id,name,slug,shortDescription,categorySlug,images,minPrice,maxPrice,createdAt`.
4. `GET /api/products/{id}` → produk + `description`, `weightGrams`, dan `variants[{id,sku,size,color,price,stock}]`; produk tanpa varian → 404 (konsisten dengan daftar).
5. Test: produk tanpa varian tidak muncul; `minPrice`/`maxPrice` benar untuk produk dengan 3 harga; `price_asc` mengurutkan menurut `minPrice`; filter kategori; pencarian `100%` tidak cocok sembarang; pagination `limit=2&offset=2`; `limit=101` → 400; endpoint tanpa login 200.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 ./internal/httpapi/...` → lulus
- `TestPublicListPriceRange`, `TestPublicListSortByMinPrice`, `TestPublicHidesProductsWithoutVariants` ada
- `make seed && curl -s 'localhost:8080/api/products?sort=price_asc&limit=2'` → JSON `items` dengan `minPrice`

## Selesai jika
- [ ] Dua endpoint publik bekerja
- [ ] `minPrice`/`maxPrice` dihitung lewat agregat query, tanpa kolom denormalisasi
- [ ] Commit: `feat(catalog): tambah daftar dan detail produk publik`

## Jebakan umum
- Pada `GROUP BY` dengan `ORDER BY CASE`, ekspresi agregat boleh dipakai di `ORDER BY`.
- Hitung `total` dengan filter yang sama persis, atau pagination salah.
