# T36: Admin: buat pengiriman dan simulasi dummy

**Fase:** 10 | **Bergantung pada:** T35 | **Perkiraan:** 75 menit

## Tujuan
Admin membuat pengiriman untuk order `paid` (resi dari provider, order jadi `shipped`) dan, hanya untuk provider dummy, menyimulasikan status berikutnya.

## File
- Buat: `backend/internal/order/shipment.go`
- Buat: `backend/internal/order/shipment_test.go`
- Buat: `backend/internal/httpapi/shipments_admin.go`
- Buat: `backend/internal/httpapi/shipments_admin_test.go`
- Ubah: `backend/internal/httpapi/router.go`
- Ubah: `backend/cmd/api/main.go`

## Langkah
1. `func (s *Service) CreateShipment(ctx, orderID int64, prov shipping.Provider, origin shipping.Origin, adminID string) (Shipment, error)`: (1) transaksi 1: kunci order, status harus `paid` (selain itu `ErrInvalidOrderState` → 409 `invalid_order_state`), belum punya shipment (`409 shipment_exists`), kumpulkan item dan alamat; (2) panggil `prov.CreateShipment` di luar transaksi; (3) transaksi 2: kunci order lagi, cek masih `paid`, insert shipment (`courier`, `service`, `cost` dari order, resi, status dari provider), `Transition(paid→shipped)`, event `shipment_created`. Jika langkah 3 gagal setelah provider sukses, log error dengan resi (kasus langka; dicatat di PLAN.md bagian 8).
2. `POST /api/admin/orders/{id}/shipment` (tanpa body) → 201 `{"orderId":12,"courier":"DUMMY","service":"REG","trackingNumber":"DMY0123456789","status":"shipped"}`. Provider gagal → 502 `shipping_provider_error`.
3. `POST /api/admin/orders/{id}/shipment/simulate-next`: hanya didaftarkan jika `deps.ShippingSimulator != nil` (diisi `main.go` hanya saat `SHIPPING_PROVIDER=dummy`; ambil lewat type assertion `prov.(shipping.Simulator)`). Memanggil `SimulateNext(ctx, tracking, current)` yang mem-`POST` notifikasi bertanda tangan ke webhook sendiri. Respons 200 `{"status":"in_transit"}`. Shipment `delivered` → 409 `no_next_status`.
4. Test: order `paid` → `shipped` + shipment + event; order `pending_payment` → 409; dua kali → 409 `shipment_exists`; dua request bersamaan → tepat satu 201; rute simulate TIDAK ada (404) saat simulator nil; urutan simulate: `shipped→in_transit→delivered` lalu order `delivered`.

## Kode acuan
Tidak ada; ikuti langkah di atas.

## Verifikasi
- `cd backend && go test -p 1 -race ./internal/order/... ./internal/httpapi/...` → lulus
- `TestCreateShipmentOnlyOnce`, `TestSimulateRouteAbsentWhenNotDummy` ada

## Selesai jika
- [ ] Dua endpoint admin pengiriman bekerja
- [ ] Route simulasi hanya ada untuk dummy
- [ ] Commit: `feat(shipping): tambah pembuatan pengiriman admin dan simulasi dummy`

## Jebakan umum
- Jangan memegang transaksi saat memanggil provider.
- Cek ulang status order di transaksi kedua; admin lain bisa bertindak di sela-sela.
