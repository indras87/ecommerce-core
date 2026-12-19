# T52: Penjaga admin per halaman dan layout admin

**Fase:** 14 | **Bergantung pada:** T51 | **Perkiraan:** 60 menit

## Tujuan
Membuat helper `guardAdmin` yang wajib dipakai di setiap halaman admin, halaman `/unauthorized`, layout sidebar, dan skrip `check-guards` yang memastikan tidak ada halaman terlewat.

## File
- Buat: `web/admin/src/lib/guard.ts`
- Buat: `web/admin/src/env.d.ts`
- Buat: `web/admin/src/layouts/AdminLayout.astro`
- Buat: `web/admin/src/pages/unauthorized.astro`
- Buat: `web/admin/scripts/check-guards.sh`
- Ubah: `web/admin/src/pages/index.astro`
- Ubah: `Makefile`

## Langkah
1. `src/lib/guard.ts` (lapisan utama; wajib di setiap halaman karena `createRouteMatcher` sudah dihapus di `@clerk/astro` v4): `export function guardAdmin(Astro): Response | undefined`: `const a = Astro.locals.auth(); if (!a.isAuthenticated) return a.redirectToSignIn(); if (a.sessionClaims?.metadata?.role !== "admin") return Astro.redirect("/unauthorized")`. Di tiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;` sebagai baris pertama frontmatter. VERIFIKASI SAAT IMPLEMENTASI: tipe `sessionClaims`; tambahkan `CustomJwtSessionClaims` di `src/env.d.ts` agar `metadata.role` bertipe.
2. `AdminLayout.astro` dengan sidebar (Dashboard `/`, Kategori `/categories`, Produk `/products`, Stok `/stock`, Voucher `/vouchers`, Order `/orders`, Retur `/returns`, User `/users`) dan `<UserButton />`. `unauthorized.astro`: pesan "Anda tidak punya akses admin" dan tombol keluar (halaman ini tidak memakai `guardAdmin`).
3. `scripts/check-guards.sh`: untuk setiap file `src/pages/**/*.astro` kecuali `unauthorized.astro` dan `sign-in/**`, gagal jika tidak mengandung `guardAdmin(`. Ubah target `check-guards` di Makefile menjadi `sh web/admin/scripts/check-guards.sh` dan pastikan masuk ke `check`.
4. `index.astro` memakai `guardAdmin` dan `AdminLayout`.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin check && pnpm --dir web/admin build` → sukses
- `make check-guards` → exit 0; tambahkan halaman uji tanpa `guardAdmin` sementara → exit 1 (lalu hapus)
- Manual: belum login → diarahkan ke sign-in; login sebagai user biasa → `/unauthorized`

## Selesai jika
- [ ] Penjaga admin ada di semua halaman
- [ ] `make check-guards` ada dan masuk `make check`
- [ ] Commit: `feat(admin): tambah penjaga admin dan layout`

## Jebakan umum
- Jangan hanya mengandalkan middleware untuk otorisasi; setiap halaman harus memanggil `guardAdmin`.
- Backend tetap memverifikasi role di setiap endpoint admin (403); penjaga frontend hanya untuk pengalaman pengguna.
