# T26: Endpoint cek ongkir

**Fase:** 7 | **Bergantung pada:** T25 | **Perkiraan:** 60 menit

## Tujuan
Endpoint `POST /api/shipping/rates` yang menghitung berat dari varian dan meminta tarif ke provider.

## File
- Buat: `backend/internal/httpapi/shipping.go`
- Buat: `backend/internal/httpapi/shipping_test.go`
- Buat: `backend/internal/shipping/fake.go`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `backend/cmd/api/main.go`

## Langkah
1. Tambahkan ke `Deps`: `Shipping shipping.Provider`, `StoreOrigin shipping.Origin`. Di `main.go` (bagian WIRING) pilih provider dari `cfg.ShippingProvider` lewat `switch`: `case "dummy": prov = shipdummy.New(cfg.DummyShippingSecret, cfg.PublicBaseURL+"/webhooks/shipping/dummy")`; `default` → error saat start. `StoreOrigin` dari `STORE_ORIGIN_CITY` dan `STORE_ORIGIN_POSTAL_CODE`.
2. `shipping/fake.go`: `type Fake struct{...}` yang mengimplementasikan `Provider` untuk test handler (tarif tetap, error bisa disuntik).
3. `POST /api/shipping/rates` (user login) body `{"address":{...},"items":[{"variantId":1,"quantity":2}]}` → 200 `{"rates":[{"courier":"DUMMY","service":"REG","price":15000,"estimatedDays":"2-3"}]}`. Validasi alamat (`Address.Validate`) → 400 `validation_error`. Berat total = Σ `weight_grams × quantity` dari database. Varian tidak ada → 400 `variant_not_found`. Error provider → 502 `shipping_provider_error`.
4. Test: alamat tidak valid (telepon `12345`, kode pos `123`); berat dihitung dari dua varian; tanpa token 401; error provider 502.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 ./internal/httpapi/...` → lulus
- `make check-deps` → exit 0

## Selesai jika
- [ ] Endpoint rates bekerja
- [ ] Pemilihan provider hanya ada di `main.go`
- [ ] Commit: `feat(shipping): tambah endpoint cek ongkir`

## Jebakan umum
- Item dengan varian yang sama dijumlahkan, bukan ditolak, di endpoint ini (di checkout duplikat ditolak).
- Jangan pakai berat dari request.
