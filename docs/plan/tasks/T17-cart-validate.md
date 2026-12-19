# T17: Validasi keranjang

**Fase:** 3 | **Bergantung pada:** T16 | **Perkiraan:** 40 menit

## Tujuan
Endpoint publik yang mengembalikan harga dan stok terbaru untuk daftar varian.

## File
- Buat: `backend/internal/httpapi/cart.go`
- Buat: `backend/internal/httpapi/cart_test.go`
- Ubah: `backend/internal/db/queries/products.sql`
- Ubah: `backend/internal/httpapi/router.go`

## Langkah
1. Query `GetVariantsByIDs :many` (`WHERE v.id = ANY(@ids::bigint[])`) dengan join produk untuk nama, gambar warna dan bobot.
2. `POST /api/cart/validate` body `{"items":[{"variantId":1,"quantity":2}]}`; 1–50 item, `quantity` 1–20. Respons `{"items":[{"variantId":1,"found":true,"name":"Kaos Polos","sku":"...","size":"m","color":"black","image":"https://...","price":99000,"stock":20,"available":true}]}` di mana `available = found && stock >= quantity`. Varian tidak ada → `{"variantId":9,"found":false,"available":false}`. Urutan respons sama dengan urutan request.
3. Test: varian ada dan cukup; stok kurang → `available=false`; varian tidak ada → `found=false`; 51 item → 400; quantity 0 → 400.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 ./internal/httpapi/...` → lulus
- `TestCartValidate*` ada

## Selesai jika
- [ ] Endpoint bekerja tanpa login
- [ ] Harga berasal dari database
- [ ] Commit: `feat(cart): tambah validasi keranjang`

## Jebakan umum
- Jangan percaya `price` apa pun yang dikirim client; field itu tidak ada di request.
- Item dengan `variantId` ganda boleh muncul dua kali di respons; jangan di-merge.
