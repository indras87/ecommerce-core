# T49: Kerangka Astro store: konfigurasi, Clerk, Svelte, Tailwind

**Fase:** 14 | **Bergantung pada:** T48 | **Perkiraan:** 60 menit

## Tujuan
Membuat app `web/store` (Astro server + Node adapter + Svelte 5 + Tailwind 4 + `@clerk/astro`) yang bisa di-build, dengan satu halaman sementara.

## File
- Buat: `web/store/package.json`
- Buat: `web/store/astro.config.mjs`
- Buat: `web/store/src/middleware.ts`
- Buat: `web/store/src/styles/global.css`
- Buat: `web/store/.env.example`
- Buat: `web/store/tsconfig.json`
- Buat: `web/store/src/pages/index.astro`
- Ubah: -

## Langkah
1. Buat `package.json` (`name: "store"`, `type: "module"`, scripts `dev: astro dev --port 4321`, `build: astro build`, `check: astro check`, `test: vitest run --passWithNoTests`) dan pasang dependensi: `pnpm --dir web/store add astro @astrojs/node @astrojs/svelte svelte @clerk/astro tailwindcss @tailwindcss/vite nanostores @nanostores/persistent @core/shared@workspace:*` dan dev: `typescript @astrojs/check vitest`. Gunakan versi stabil terbaru. `tsconfig.json` memperluas `astro/tsconfigs/strict` dan menyertakan `.astro/types.d.ts`.
2. `astro.config.mjs` (lihat Kode acuan): `output: "server"`, `adapter: node({ mode: "standalone" })`, `integrations: [clerk(), svelte()]`, `vite: { plugins: [tailwindcss()], ssr: { noExternal: ["@core/shared"] } }`, `server: { port: 4321 }`.
3. `src/styles/global.css`: `@import "tailwindcss";`. `src/middleware.ts`: `import { clerkMiddleware } from "@clerk/astro/server"; export const onRequest = clerkMiddleware();`.
4. `index.astro` sementara: halaman HTML minimal yang mengimpor `global.css` dan menampilkan judul "Toko". `.env.example`: lihat PLAN.md bagian 10.2.

## Kode acuan
Sumber: https://clerk.com/docs/astro/getting-started/quickstart dan https://clerk.com/docs/references/astro/clerk-middleware (VERIFIKASI SAAT IMPLEMENTASI).
```js
import { defineConfig } from "astro/config";
import node from "@astrojs/node";
import svelte from "@astrojs/svelte";
import clerk from "@clerk/astro";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  output: "server",
  adapter: node({ mode: "standalone" }),
  integrations: [clerk(), svelte()],
  vite: { plugins: [tailwindcss()], ssr: { noExternal: ["@core/shared"] } },
  server: { port: 4321 },
});
```
Catatan: pada `@clerk/astro` v4 `createRouteMatcher` sudah dihapus; pemeriksaan auth dilakukan di tiap halaman/endpoint (`Astro.locals.auth()`).

## Verifikasi
- `pnpm --dir web/store check` → 0 error
- `pnpm --dir web/store build` → sukses
- `make dev-store` lalu `curl -sI localhost:4321` → 200

## Selesai jika
- [ ] Store naik di port 4321 dengan Clerk dan Tailwind aktif
- [ ] `astro check` dan `build` lulus
- [ ] Commit: `feat(store): tambah kerangka Astro dengan Clerk, Svelte dan Tailwind`

## Jebakan umum
- Svelte 5 memakai runes (`$state`, `$props`); jangan memakai sintaks Svelte 4.
- Env tanpa prefix `PUBLIC_` tidak ada di browser; `API_URL` hanya server, `PUBLIC_API_URL` untuk browser.
