# T48: Shared: tipe API, apiFetch, upload Cloudinary

**Fase:** 14 | **Bergantung pada:** T47 | **Perkiraan:** 75 menit

## Tujuan
Menambah tipe TypeScript untuk respons API, `apiFetch` dengan `ApiError`, dan `uploadToCloudinary`.

## File
- Buat: `web/shared/src/types.ts`
- Buat: `web/shared/src/api.ts`
- Buat: `web/shared/src/api.test.ts`
- Buat: `web/shared/src/cloudinary.ts`
- Buat: `web/shared/src/cloudinary.test.ts`
- Ubah: `web/shared/src/index.ts`

## Langkah
1. `types.ts`: tipe untuk bentuk JSON di PLAN.md bagian 7: `Page<T>`, `Category`, `Variant`, `ProductSummary`, `ProductDetail`, `CartValidationItem`, `Address`, `ShippingRate`, `VoucherPreview`, `CheckoutResponse`, `OrderSummary`, `OrderView`, `OrderEvent`, `RefundView`, `ReturnSummary`, `ReturnDetail`, `AdminOrderView`, `VoucherAdmin`, `InventoryVariant`, `Movement`, `DashboardSummary`, `ChartPoint`, `AdminUser`. Semua uang bertipe `number`. Konstanta `SIZES`, `COLORS` (sama dengan daftar backend, lihat PLAN.md bagian 4) dan `RETURN_REASONS`.
2. `api.ts`: `class ApiError extends Error { status: number; code: string; details?: unknown }`. `apiFetch<T>(baseUrl: string, path: string, opts?: { method?: string; body?: unknown; token?: string | null; signal?: AbortSignal; fetchImpl?: typeof fetch }): Promise<T>`: header `Authorization: Bearer <token>` jika token ada, `Content-Type: application/json` jika ada body; respons 204 → `undefined`; respons non-2xx → baca `{error:{code,message,details}}` lalu `throw new ApiError`; jika body bukan JSON tetap `ApiError` dengan `code: "unknown"`.
3. `cloudinary.ts`: `uploadToCloudinary(file: File, opts: { cloudName: string; uploadPreset: string; fetchImpl?: typeof fetch }): Promise<string>` → `POST https://api.cloudinary.com/v1_1/<cloudName>/image/upload` dengan `FormData` (`file`, `upload_preset`), mengembalikan `secure_url`; error → `Error` dengan pesan Indonesia. Batasi ukuran file 5 MB dan tipe `image/*` sebelum mengunggah.
4. Test dengan `fetchImpl` palsu: header token ada; 401 → `ApiError` dengan `status 401` dan `code`; 204 → `undefined`; body bukan JSON; upload mengembalikan `secure_url`; file 6 MB ditolak tanpa memanggil fetch.
5. Ekspor semua dari `index.ts`.

## Kode acuan
Sumber: https://cloudinary.com/documentation/upload_images#unsigned_upload (unsigned upload memerlukan `upload_preset` bertipe unsigned).

## Verifikasi
- `pnpm --dir web/shared test && pnpm --dir web/shared check` → lulus
- `TestApiFetchErrors` setara (`api.test.ts`) dan `cloudinary.test.ts` ada

## Selesai jika
- [ ] Shared menyediakan tipe, apiFetch, formatRupiah, upload
- [ ] Test lulus
- [ ] Commit: `feat(web): tambah tipe API, apiFetch dan upload Cloudinary`

## Jebakan umum
- Jangan `JSON.stringify` `FormData`; biarkan browser mengatur `Content-Type` multipart.
- Tipe harus mengikuti PLAN.md bagian 7; jika kontrak berubah saat implementasi backend, perbarui di sini.
