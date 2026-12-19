# T55: Store: state keranjang, halaman keranjang, validasi ulang

**Fase:** 15 | **Bergantung pada:** T54 | **Perkiraan:** 90 menit

## Tujuan
Store keranjang (nanostores + persistent) dengan logika yang dites, halaman keranjang yang memvalidasi ulang harga dan stok ke API, dan badge jumlah di header.

## File
- Buat: `web/store/src/stores/cart.ts`
- Buat: `web/store/src/stores/cart.test.ts`
- Buat: `web/store/src/components/CartView.svelte`
- Buat: `web/store/src/components/CartBadge.svelte`
- Buat: `web/store/src/pages/cart.astro`
- Ubah: `web/store/src/layouts/Layout.astro`

## Langkah
1. `cart.ts`: `type CartLine = { variantId: number; quantity: number; name: string; sku: string; size: string; color: string; image: string; price: number }`. `export const cart = persistentAtom<CartLine[]>("cart", [], { encode: JSON.stringify, decode: JSON.parse })`. Fungsi murni yang bisa dites: `addItem(lines, item, max?)` (gabungkan `variantId` sama, batas quantity 20, tidak melebihi `max` stok), `setQuantity(lines, variantId, q)` (q <= 0 menghapus), `removeItem`, `clear`, `subtotal(lines)`, `count(lines)`. Wrapper yang memutakhirkan atom: `addToCart`, `updateQuantity`, `removeFromCart`, `clearCart`.
2. `cart.test.ts` (vitest): gabung varian sama, batas 20, batas stok, q=0 menghapus, subtotal, count, decode data rusak → fallback `[]` (bungkus decode dengan try/catch).
3. `CartView.svelte` (runes): saat mount panggil `clientApi("/api/cart/validate", {method:"POST", body:{items}})` (publik, tanpa token); perbarui `price`, `name`, dan tandai baris `available=false`/`found=false` dengan peringatan ("Stok tinggal N" / "Produk tidak tersedia"); baris tidak tersedia bisa dihapus; tombol "Checkout" dinonaktifkan jika ada baris tidak tersedia atau keranjang kosong; tampilkan subtotal dengan `formatRupiah`. Hindari lompatan tata letak saat data diperbarui.
4. `CartBadge.svelte` menampilkan `count` dan dipasang di header `Layout.astro` dengan `client:load`. `cart.astro` memuat `CartView` dengan `client:load`.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store test` → lulus (`cart.test.ts`)
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses

## Selesai jika
- [ ] Keranjang tersimpan di browser dan memvalidasi ulang
- [ ] Logika keranjang dites
- [ ] Commit: `feat(store): tambah keranjang dengan validasi ulang`

## Jebakan umum
- `persistentAtom` hanya di browser; jangan membaca `cart.get()` di frontmatter Astro (server).
- Harga di keranjang hanya tampilan; checkout mengirim `variantId` dan `quantity` saja.
