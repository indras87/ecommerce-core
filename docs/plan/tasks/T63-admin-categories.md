# T63: Admin: kelola kategori

**Fase:** 16 | **Bergantung pada:** T62 | **Perkiraan:** 60 menit

## Tujuan
Halaman daftar kategori dengan tambah, ubah, dan hapus.

## File
- Buat: `web/admin/src/pages/categories/index.astro`
- Buat: `web/admin/src/components/CategoryManager.svelte`
- Buat: `web/admin/src/lib/slug.ts`
- Buat: `web/admin/src/lib/slug.test.ts`
- Ubah: -

## Langkah
1. Baris pertama frontmatter setiap halaman: `const denied = guardAdmin(Astro); if (denied) return denied;`.
2. `lib/slug.ts`: `slugify(name)` huruf kecil, spasi dan non-alfanumerik → `-`, rapikan `-` ganda; tulis test (`"Kaos Polos!"` → `kaos-polos`).
3. `categories/index.astro`: ambil `GET /api/categories` dan render `CategoryManager` (`client:load`).
4. `CategoryManager.svelte`: tabel dengan tombol ubah (inline) dan hapus (konfirmasi); form tambah (nama, slug otomatis dari nama tetapi bisa diubah). Panggil `POST/PUT/DELETE /api/admin/categories`. Tangani `slug_taken` dan `category_in_use` dengan pesan Indonesia.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `pnpm --dir web/admin test && pnpm --dir web/admin check && make check-guards` → sukses

## Selesai jika
- [ ] CRUD kategori bekerja
- [ ] Test `slugify` lulus
- [ ] Commit: `feat(admin): tambah kelola kategori`

## Jebakan umum
- Setiap halaman WAJIB memanggil `guardAdmin` (dicek `make check-guards`).
- Island Svelte memakai `clientApi` dengan token Clerk; backend tetap menegakkan 401/403.
