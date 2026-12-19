# T25: Interface shipping dan provider dummy

**Fase:** 7 | **Bergantung pada:** T24 | **Perkiraan:** 90 menit

## Tujuan
Mendefinisikan interface pengiriman yang muat untuk Biteship/RajaOngkir dan implementasi `dummy` (tarif deterministik, resi `DMY...`, notifikasi bertanda tangan HMAC).

## File
- Buat: `backend/internal/shipping/shipping.go`
- Buat: `backend/internal/shipping/address.go`
- Buat: `backend/internal/shipping/dummy/dummy.go`
- Buat: `backend/internal/shipping/dummy/dummy_test.go`
- Buat: `backend/internal/shipping/address_test.go`
- Ubah: -

## Langkah
1. `shipping.go`: tipe dan interface (lihat Kode acuan). Status internal: `StatusPending`, `StatusShipped`, `StatusInTransit`, `StatusDelivered`, `StatusFailed`; `Rank(status) int` (pending 0, shipped 1, in_transit 2, delivered 3, failed 4) dipakai untuk menolak status mundur.
2. `address.go`: `type Address struct{ RecipientName, Phone, Address, District, City, Province, PostalCode, AreaID string }` dan `Validate() error` dengan aturan: `RecipientName` 2–100; `Phone` hanya digit, panjang 9–15, diawali `0` atau `62`; `Address` 5–255; `District`, `City`, `Province` 2–100; `PostalCode` tepat 5 digit; `AreaID` opsional maks 100. Pesan error berbahasa Indonesia dan menyebut nama field JSON.
3. `dummy/dummy.go`: `type Provider struct{ Secret string; Client *http.Client; PostURL string }`. `Rates`: berat dibulatkan ke atas ke kg (`kg = ceil(grams/1000)`, minimum 1); `REG` = 10000 + 5000×kg (estimasi "2-3" hari), `EXPRESS` = 20000 + 8000×kg (estimasi "1"); kurir `DUMMY`. `CreateShipment` → resi `DMY` + 10 digit acak (`crypto/rand`), status `shipped`, `ProviderRef` = resi. `ParseNotification(r)`: baca body mentah, verifikasi header `X-Dummy-Signature` = hex HMAC-SHA256(secret, body) dengan `hmac.Equal`; JSON `{"trackingNumber":"DMY...","status":"in_transit"}`; tanda tangan salah → `shipping.ErrInvalidSignature`. `SimulateNext(ctx, trackingNumber, current Status)`: tentukan status berikutnya (`shipped→in_transit→delivered`; `delivered` → error `ErrNoNextStatus`), tanda tangani body, `POST` ke `PostURL` (URL webhook backend sendiri).
4. Tulis test: tarif untuk 1 g, 1000 g, 1001 g (1, 1, 2 kg); format resi `^DMY\d{10}$`; tanda tangan valid/invalid/body diubah; `SimulateNext` berurutan memakai `httptest.Server` yang menangkap body dan header.
5. Provider dummy tidak boleh diimpor oleh package lain selain `cmd/api` (dicek `make check-deps`).

## Kode acuan
```go
package shipping

type Origin struct{ City, PostalCode string }
type Item struct{ Name string; Value int64; WeightGrams, Quantity int }
type RateRequest struct {
	Origin      Origin
	Destination Address
	WeightGrams int
	Items       []Item
}
type Rate struct {
	Courier, Service string
	Price            int64
	EstimatedDays    string
}
type ShipmentRequest struct {
	Reference   string // mis. "ORDER-123"
	Origin      Origin
	Destination Address
	Courier, Service string
	Items       []Item
}
type Shipment struct{ TrackingNumber, ProviderRef string; Status Status }
type Notification struct {
	TrackingNumber, ProviderRef string
	Status Status
	Raw    []byte
}
type Provider interface {
	Name() string
	Rates(ctx context.Context, req RateRequest) ([]Rate, error)
	CreateShipment(ctx context.Context, req ShipmentRequest) (Shipment, error)
	// ParseNotification memverifikasi tanda tangan dan mem-parse request webhook.
	ParseNotification(r *http.Request) (Notification, error)
}
// Simulator hanya diimplementasikan provider dummy.
type Simulator interface {
	SimulateNext(ctx context.Context, trackingNumber string, current Status) (Status, error)
}
```

## Verifikasi
- `cd backend && go test ./internal/shipping/...` → lulus
- `make check-deps` → exit 0 (package `shipping` tidak mengimpor `dummy`)
- `TestRatesRoundUpKg`, `TestAddressValidate`, `TestNotificationSignature`, `TestSimulateNext` ada

## Selesai jika
- [ ] Interface dan dummy shipping ada dengan test
- [ ] Validasi alamat sesuai aturan
- [ ] Commit: `feat(shipping): tambah interface dan provider dummy`

## Jebakan umum
- Bandingkan HMAC dengan `hmac.Equal`, bukan `==`.
- Baca body request SEKALI (`io.ReadAll`) lalu pakai bytes yang sama untuk verifikasi dan parse.
