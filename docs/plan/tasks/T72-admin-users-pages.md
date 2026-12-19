# T72: Admin: halaman user (daftar, detail, buat, hapus)

**Fase:** 16 | **Bergantung pada:** T71 | **Perkiraan:** 60 menit

## Tujuan
Halaman kelola user lewat API admin: daftar, detail, buat, hapus.

## File
- Buat: `web/admin/src/pages/users/index.astro`
- Buat: `web/admin/src/pages/users/new.astro`
- Buat: `web/admin/src/pages/users/[id].astro`
- Buat: `web/admin/src/components/UserForm.svelte`
- Buat: `web/admin/src/lib/userForm.ts`
- Buat: `web/admin/src/lib/userForm.test.ts`
- Ubah: -

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `lib/userForm.ts`: `validateUser(input)`: `firstName`, `lastName`, `username` 2–50 karakter; `password` 8–50; minimal satu email berformat `^[^\s@]+@[^\s@]+\.[^\s@]+$`. Tulis test.
3. `users/index.astro`: `GET /api/admin/users` dengan pagination, tabel nama, username, email, tanggal dibuat, link detail. `users/[id].astro`: detail dan tombol hapus (`DeleteButton` ke `DELETE /api/admin/users/{id}`; `cannot_delete_self` → pesan). `users/new.astro` + `UserForm.svelte`: `POST /api/admin/users`.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin test && pnpm --dir web/admin check && pnpm --dir web/admin build && make check-guards` → sukses

## Selesai jika
- [ ] Empat operasi user admin tersedia di UI
- [ ] Validasi form sama dengan backend
- [ ] Commit: `feat(admin): tambah halaman kelola user`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
