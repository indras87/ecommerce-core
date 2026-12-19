# T51: Kerangka Astro admin: konfigurasi dan helper API

**Fase:** 14 | **Bergantung pada:** T50 | **Perkiraan:** 60 menit

## Tujuan
Membuat app `web/admin` dengan konfigurasi yang sama seperti store (port 4322), helper API server/browser, dan halaman sementara.

## File
- Buat: `web/admin/package.json`
- Buat: `web/admin/astro.config.mjs`
- Buat: `web/admin/src/middleware.ts`
- Buat: `web/admin/src/lib/api.ts`
- Buat: `web/admin/src/styles/global.css`
- Buat: `web/admin/.env.example`
- Buat: `web/admin/src/pages/index.astro`
- Ubah: -

## Langkah
1. Salin pola `store-skeleton` ke `web/admin` dengan `name: "admin"`, port 4322 (`astro dev --port 4322`), dan dependensi yang sama ditambah `chart.js` (tanpa `nanostores`). Salin `tsconfig.json` dan `global.css`.
2. `src/middleware.ts`: `clerkMiddleware((auth, context) => {...})` yang, untuk path selain `/unauthorized` dan `/sign-in*`, mengalihkan user belum login ke sign-in (`auth().redirectToSignIn()`) sebagai lapisan pertama (pencocokan path polos dari `new URL(context.request.url).pathname`; lihat PLAN.md bagian 11.6).
3. `src/lib/api.ts`: `serverApi` dan `clientApi` seperti di store (task T50), memakai `API_URL` dan `PUBLIC_API_URL`.
4. `index.astro` sementara menampilkan judul "Admin". `.env.example`: lihat PLAN.md bagian 10.3. Halaman sign-in admin: `src/pages/sign-in/[...index].astro` dengan `<SignIn />`.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin check && pnpm --dir web/admin build` → sukses
- `make dev-admin` lalu `curl -sI localhost:4322` → 200 atau redirect ke sign-in

## Selesai jika
- [ ] Admin naik di port 4322
- [ ] `astro check` dan `build` lulus
- [ ] Commit: `feat(admin): tambah kerangka Astro admin`

## Jebakan umum
- Pemeriksaan di middleware saja TIDAK cukup; penjaga per halaman dibuat di task berikutnya.
- Jangan membagikan `.env` antara store dan admin; masing-masing punya `.env`.
