# T47: Workspace pnpm web/ dan paket shared dasar

**Fase:** 14 | **Bergantung pada:** T46 | **Perkiraan:** 45 menit

## Tujuan
Menyiapkan workspace pnpm di `web/` dengan paket `@core/shared` (TypeScript, vitest) dan `formatRupiah`.

## File
- Buat: `web/package.json`
- Buat: `web/pnpm-workspace.yaml`
- Buat: `web/shared/package.json`
- Buat: `web/shared/tsconfig.json`
- Buat: `web/shared/src/money.ts`
- Buat: `web/shared/src/money.test.ts`
- Buat: `web/shared/src/index.ts`
- Ubah: -

## Langkah
1. Cek `pnpm --version` (butuh pnpm 9+). `web/package.json`: `{"private":true,"name":"web","scripts":{}}`. `web/pnpm-workspace.yaml`: `packages: ["shared", "store", "admin"]`.
2. `web/shared/package.json`: `name: "@core/shared"`, `type: "module"`, `exports: {".": "./src/index.ts"}`, scripts `test: vitest run`, `check: tsc --noEmit`, devDependencies `typescript`, `vitest`. Jalankan `pnpm --dir web install`.
3. `web/shared/tsconfig.json`: `strict: true`, `module: ESNext`, `moduleResolution: Bundler`, `target: ES2022`, `noEmit: true`, `include: ["src"]`.
4. `money.ts`: `export const rupiah = new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 })`; `export function formatRupiah(n: number): string { return rupiah.format(n) }`; `export function formatPriceRange(min: number | null, max: number | null): string` → `"Rp99.000"` jika sama, `"Rp99.000 – Rp119.000"` jika beda, `""` jika null.
5. `money.test.ts`: `formatRupiah(99000)` mengandung `99.000` dan `Rp`; `formatPriceRange(1,1)` satu harga; beda → ada ` – `; null → string kosong. Normalisasi spasi non-breaking (`\u00a0`) di test dengan `.replace(/\u00a0/g, " ")`.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web install` → sukses
- `pnpm --dir web/shared test` → lulus
- `pnpm --dir web/shared check` → tanpa error
- `make test-web` dan `make check` → lulus

## Selesai jika
- [ ] Workspace dan `@core/shared` berjalan
- [ ] `formatRupiah` ada dengan test
- [ ] Commit: `feat(web): tambah workspace pnpm dan shared money`

## Jebakan umum
- `Intl.NumberFormat` id-ID memakai spasi non-breaking setelah `Rp`; test jangan membandingkan string mentah.
- Commit `pnpm-lock.yaml`.
