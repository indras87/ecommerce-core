# T53: Store: halaman sign-in dan sign-up

**Fase:** 15 | **Bergantung pada:** T52 | **Perkiraan:** 30 menit

## Tujuan
Menambah halaman masuk dan daftar memakai komponen Clerk.

## File
- Buat: `web/store/src/pages/sign-in/[...index].astro`
- Buat: `web/store/src/pages/sign-up/[...index].astro`
- Ubah: `web/store/.env.example`

## Langkah
1. Buat dua halaman dengan `Layout` dan komponen `<SignIn />` / `<SignUp />` dari `@clerk/astro/components`.
2. Tambahkan env `PUBLIC_CLERK_SIGN_IN_URL=/sign-in` dan `PUBLIC_CLERK_SIGN_UP_URL=/sign-up` ke `.env.example`.
3. Buat helper `requireUser(Astro)` di `src/lib/auth.ts`: jika belum login → `Astro.redirect('/sign-in?redirect_url=' + encodeURIComponent(path))`, dipakai oleh semua halaman yang butuh login di task berikutnya.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/store check && pnpm --dir web/store build` → sukses
- Manual: `/sign-in` dan `/sign-up` tampil form Clerk

## Selesai jika
- [ ] Dua halaman auth ada
- [ ] `requireUser` tersedia
- [ ] Commit: `feat(store): tambah halaman sign-in dan sign-up`

## Jebakan umum
- Rute `[...index].astro` wajib agar sub-langkah Clerk (verifikasi email) berfungsi.
- Antarmuka berbahasa Indonesia; atur `localization` Clerk jika tersedia.
