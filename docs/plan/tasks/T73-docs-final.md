# T73: Dokumentasi akhir: README dan docs/INTEGRATIONS.md

**Fase:** 17 | **Bergantung pada:** T72 | **Perkiraan:** 75 menit

## Tujuan
Menulis `README.md` (cara menjalankan, arsitektur, env) dan `docs/INTEGRATIONS.md` (disalin dari PLAN.md bagian 9), lalu memverifikasi seluruh Definition of Done.

## File
- Buat: `docs/INTEGRATIONS.md`
- Ubah: `README.md`
- Ubah: `docs/plan/PLAN.md`

## Langkah
1. `README.md`: deskripsi proyek; arsitektur singkat (backend Go monolith, web/store, web/admin, PostgreSQL, Mailpit); prasyarat (Go, Node, pnpm, Docker); langkah mulai cepat (`cp` semua `.env.example`, isi kunci Clerk dan Cloudinary, `make up`, `make migrate`, `make seed`, `make dev-api`, `make dev-store`, `make dev-admin`); tabel port; daftar target Makefile; cara menjalankan test (`make check`); daftar fitur dan di luar lingkup; tautan ke `docs/INTEGRATIONS.md` dan `docs/plan/PLAN.md`; catatan keamanan (webhook bertanda tangan, secret dari env).
2. `docs/INTEGRATIONS.md`: salin bagian 9 PLAN.md (interface Go payment dan shipping, tabel pemetaan status Midtrans dan Biteship, rumus signature Midtrans, metode pembayaran yang mendukung refund, langkah membuat adapter baru). Sesuaikan agar cocok dengan kode final (nama tipe dan file yang sebenarnya).
3. Jalankan seluruh skenario uji manual di PLAN.md bagian 15 dan centang hasilnya di `docs/plan/PROGRESS.md` jika file itu dipakai; catat penyimpangan di PLAN.md `## Log Deviasi`.
4. Jalankan `grep -rniE 'cl[a]ude|anthrop[i]c|open[a]i|chatg[p]t|cod[e]x|copil[o]t|gem[i]ni|k[i]ro|co-author[e]d-by|generate[d] (with|by)|\bA[I]\b|ag[e]nt|\bLL[M]\b' README.md docs --exclude-dir=goals` → tidak ada hasil.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `make check` → lulus
- `make check-deps` dan `make check-guards` → exit 0
- Perintah grep di atas → tanpa hasil
- Semua skenario di PLAN.md bagian 15 dijalankan manual dan berhasil

## Selesai jika
- [ ] `README.md` dan `docs/INTEGRATIONS.md` selesai
- [ ] Definition of Done global terpenuhi
- [ ] Commit: `docs: tambah README dan panduan integrasi provider`

## Jebakan umum
- Jangan menulis contoh yang tidak pernah dijalankan; salin perintah langsung dari Makefile.
- Pastikan `.env.example` ketiga app sinkron dengan tabel env di README.
