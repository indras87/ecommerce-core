# T02: Kerangka module Go dan config dari env

**Fase:** 0 | **Bergantung pada:** T01 | **Perkiraan:** 60 menit

## Tujuan
Membuat module Go `backend/`, daftar tool CLI di `go.mod`, dan paket `internal/config` yang membaca env dengan validasi.

## File
- Buat: `backend/go.mod`
- Buat: `backend/internal/config/config.go`
- Buat: `backend/internal/config/config_test.go`
- Buat: `backend/cmd/api/main.go`
- Buat: `backend/.env.example`
- Ubah: -

## Langkah
1. Dari folder `backend/` jalankan `go mod init ecommerce-core/backend`. Pakai Go stabil terbaru dan pastikan baris `go 1.xx` di `go.mod` sesuai `go version` (minimal 1.24 karena directive `tool`).
2. Tambahkan tool: `go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@latest` dan `go get -tool github.com/pressly/goose/v3/cmd/goose@latest`. Pastikan `go.mod` berisi dua baris `tool ...`. Cek dengan `go tool sqlc version` dan `go tool goose -version`.
3. Buat `internal/config/config.go`: struct `Config` dengan semua env backend (lihat tabel di PLAN.md bagian 10) dan fungsi `Load() (Config, error)` yang membaca `os.Getenv`. Gunakan helper privat `str(key, def)`, `dur(key, def)`, `intv(key, def)`. Kumpulkan SEMUA env wajib yang kosong lalu kembalikan satu error berisi daftar nama variabelnya (jangan berhenti di yang pertama).
4. Wajib: `DATABASE_URL`, `PUBLIC_BASE_URL`, `STORE_URL`, `ADMIN_URL`, `CLERK_SECRET_KEY`, `CLERK_WEBHOOK_SECRET`, `CLOUDINARY_CLOUD_NAME`, `STORE_ORIGIN_CITY`, `STORE_ORIGIN_POSTAL_CODE`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM`. `DUMMY_PAYMENT_SECRET` wajib hanya jika `PAYMENT_PROVIDER=dummy`; `DUMMY_SHIPPING_SECRET` wajib hanya jika `SHIPPING_PROVIDER=dummy`. `PAYMENT_PROVIDER` dan `SHIPPING_PROVIDER` default `dummy`.
5. Default: `HTTP_ADDR=:8080`, `PAYMENT_TTL=30m`, `LOW_STOCK_THRESHOLD=5`, `RETURN_WINDOW_DAYS=7`, `CORS_ALLOWED_ORIGINS` = `STORE_URL,ADMIN_URL` (dipecah koma, spasi di-trim). Validasi `PAYMENT_PROVIDER` dan `SHIPPING_PROVIDER` hanya boleh `dummy` untuk saat ini (error jika lain).
6. Buat `cmd/api/main.go` minimal: panggil `config.Load()`, jika error `slog.Error` lalu `os.Exit(1)`, jika sukses `slog.Info("config loaded")`. Server HTTP ditambahkan di task T11.
7. Buat `backend/.env.example` dengan semua env dan nilai contoh lokal (lihat PLAN.md bagian 10).
8. Tulis `config_test.go` (table test dengan `t.Setenv`): semua env wajib terisi → sukses; satu env hilang → error menyebut namanya; dua hilang → error menyebut keduanya; `DUMMY_PAYMENT_SECRET` kosong dengan `PAYMENT_PROVIDER=dummy` → error; `CORS_ALLOWED_ORIGINS` kosong → default dari `STORE_URL` dan `ADMIN_URL`; `PAYMENT_PROVIDER=midtrans` → error.

## Kode acuan
```go
type Config struct {
	AppEnv, HTTPAddr, DatabaseURL, PublicBaseURL, StoreURL, AdminURL string
	CORSAllowedOrigins []string
	ClerkSecretKey, ClerkWebhookSecret string
	SMTPHost, SMTPPort, SMTPUser, SMTPPass, SMTPFrom string
	PaymentProvider, ShippingProvider string
	DummyPaymentSecret, DummyShippingSecret string
	PaymentTTL time.Duration
	StoreOriginCity, StoreOriginPostalCode string
	LowStockThreshold, ReturnWindowDays int
	CloudinaryCloudName string
}
func Load() (Config, error)
```

## Verifikasi
- `cd backend && go test ./internal/config/...` → lulus
- `cd backend && go build ./...` → sukses
- `cd backend && go tool sqlc version && go tool goose -version` → keduanya mencetak versi
- Test `TestLoadMissingRequired`, `TestLoadDummySecretsConditional`, `TestLoadCORSDefault` ada dan lulus

## Selesai jika
- [ ] `go.mod` memuat directive `tool` untuk sqlc dan goose
- [ ] Satu error menyebut semua env wajib yang hilang
- [ ] Commit: `feat(backend): tambah module Go dan config dari env`

## Jebakan umum
- Jangan menambah library config. Cukup `os.Getenv`.
- `TEST_DATABASE_URL` hanya dipakai test, bukan bagian `Config`.
- Jangan commit file `.env`; hanya `.env.example`.
