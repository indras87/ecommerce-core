# T50: Store: layout, header, dan helper API

**Fase:** 14 | **Bergantung pada:** T49 | **Perkiraan:** 45 menit

## Tujuan
Menambah layout store (header, footer), helper pemanggilan API dari server Astro dan dari browser, dan halaman beranda sementara memakai layout.

## File
- Buat: `web/store/src/layouts/Layout.astro`
- Buat: `web/store/src/lib/api.ts`
- Ubah: `web/store/src/pages/index.astro`

## Langkah
1. `src/lib/api.ts`: (1) `serverApi<T>(locals, path, opts)` yang memanggil `apiFetch(import.meta.env.API_URL, path, { ...opts, token: await locals.auth().getToken() })`; (2) `clientApi<T>(path, opts)` untuk island Svelte yang memakai `import.meta.env.PUBLIC_API_URL` dan token dari `clientToken()` (lihat PLAN.md bagian 11.7). VERIFIKASI SAAT IMPLEMENTASI (dokumentasi `@clerk/astro` terbaru): bentuk `locals.auth()` dan cara mengambil token di browser.
2. `Layout.astro`: `<html lang="id">`, import `global.css`, header berisi logo, link Produk (`/products`), Keranjang (`/cart`; angka jumlah diisi di T55), Pesanan (`/orders`), Retur (`/returns`), dan `<SignedIn><UserButton/></SignedIn><SignedOut><a href="/sign-in">Masuk</a></SignedOut>` dari `@clerk/astro/components`. Footer sederhana. Prop `title`.
3. `index.astro`: pakai `Layout` dengan judul "Toko".

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses
- Manual: beranda menampilkan header dengan tombol Masuk saat belum login

## Selesai jika
- [ ] Layout dan helper API tersedia untuk task store berikutnya
- [ ] `astro check` lulus
- [ ] Commit: `feat(store): tambah layout dan helper API`

## Jebakan umum
- `serverApi` hanya untuk kode server (frontmatter Astro); island Svelte memakai `clientApi`.
- Jangan menaruh `CLERK_SECRET_KEY` di variabel `PUBLIC_`.
