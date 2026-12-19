# Pengecekan manual

- T10: verifikasi token Clerk asli. Isi `CLERK_SECRET_KEY` asli di `backend/.env`, ambil session token dari akun yang claim `metadata`, `email`, `name` sudah diatur (PLAN.md bagian 13), lalu panggil rute yang memakai `RequireUser` dan `RequireAdmin` dengan header `Authorization: Bearer <token>`. Harapan: 401 tanpa token, 403 untuk bukan admin, 200 untuk admin.
