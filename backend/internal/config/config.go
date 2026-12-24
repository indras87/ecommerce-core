// Package config membaca konfigurasi backend dari environment variable.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv, HTTPAddr, DatabaseURL, PublicBaseURL, StoreURL, AdminURL string
	CORSAllowedOrigins                                               []string
	ClerkSecretKey, ClerkWebhookSecret                               string
	SMTPHost, SMTPPort, SMTPUser, SMTPPass, SMTPFrom                 string
	PaymentProvider, ShippingProvider                                string
	DummyPaymentSecret, DummyShippingSecret                          string
	MidtransServerKey                                                string
	MidtransProduction                                               bool
	PaymentTTL                                                       time.Duration
	StoreOriginCity, StoreOriginPostalCode                           string
	LowStockThreshold, ReturnWindowDays                              int
	// TrustedProxies: jumlah proxy di depan API (1 di belakang Caddy). 0 = batas per alamat IP mati.
	TrustedProxies      int
	CloudinaryCloudName string
	// SentryDSN kosong berarti error hanya di-log.
	SentryDSN string
	// SeedOnStart mengisi data contoh saat API mulai. Jangan nyalakan di toko sungguhan.
	SeedOnStart bool
}

func str(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func dur(key string, def time.Duration, errs *[]string) time.Duration {
	v := str(key, "")
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		*errs = append(*errs, key+" tidak valid")
		return def
	}
	return d
}

func intv(key string, def int, errs *[]string) int {
	v := str(key, "")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		*errs = append(*errs, key+" tidak valid")
		return def
	}
	return n
}

// Load membaca semua env dan mengembalikan satu error berisi semua masalah.
func Load() (Config, error) {
	var missing, invalid []string
	req := func(key string) string {
		v := str(key, "")
		if v == "" {
			missing = append(missing, key)
		}
		return v
	}
	// URL basis disambung dengan path berawalan "/"; garis miring di akhir menghasilkan "//".
	reqURL := func(key string) string { return strings.TrimRight(req(key), "/") }

	c := Config{
		AppEnv:                str("APP_ENV", "development"),
		HTTPAddr:              str("HTTP_ADDR", ":8080"),
		DatabaseURL:           req("DATABASE_URL"),
		PublicBaseURL:         reqURL("PUBLIC_BASE_URL"),
		StoreURL:              reqURL("STORE_URL"),
		AdminURL:              reqURL("ADMIN_URL"),
		ClerkSecretKey:        req("CLERK_SECRET_KEY"),
		ClerkWebhookSecret:    req("CLERK_WEBHOOK_SECRET"),
		CloudinaryCloudName:   req("CLOUDINARY_CLOUD_NAME"),
		StoreOriginCity:       req("STORE_ORIGIN_CITY"),
		StoreOriginPostalCode: req("STORE_ORIGIN_POSTAL_CODE"),
		SMTPHost:              req("SMTP_HOST"),
		SMTPPort:              req("SMTP_PORT"),
		SMTPFrom:              req("SMTP_FROM"),
		SMTPUser:              str("SMTP_USER", ""),
		SMTPPass:              str("SMTP_PASS", ""),
		PaymentProvider:       str("PAYMENT_PROVIDER", "dummy"),
		ShippingProvider:      str("SHIPPING_PROVIDER", "dummy"),
		PaymentTTL:            dur("PAYMENT_TTL", 30*time.Minute, &invalid),
		LowStockThreshold:     intv("LOW_STOCK_THRESHOLD", 5, &invalid),
		ReturnWindowDays:      intv("RETURN_WINDOW_DAYS", 7, &invalid),
	}
	boolv := func(key string) bool {
		v := str(key, "false")
		if v != "true" && v != "false" {
			invalid = append(invalid, key+" harus true atau false")
		}
		return v == "true"
	}
	c.SeedOnStart = boolv("SEED_ON_START")
	c.SentryDSN = str("SENTRY_DSN", "")
	// production menolak pengaturan uji coba; server uji coba memakai APP_ENV=staging.
	if c.AppEnv == "production" {
		if c.PaymentProvider == "dummy" {
			invalid = append(invalid, "PAYMENT_PROVIDER tidak boleh dummy di production")
		}
		if c.ShippingProvider == "dummy" {
			invalid = append(invalid, "SHIPPING_PROVIDER tidak boleh dummy di production")
		}
		if c.SeedOnStart {
			invalid = append(invalid, "SEED_ON_START harus false di production")
		}
		for name, v := range map[string]string{"PUBLIC_BASE_URL": c.PublicBaseURL, "STORE_URL": c.StoreURL, "ADMIN_URL": c.AdminURL} {
			if !strings.HasPrefix(v, "https://") {
				invalid = append(invalid, name+" harus https di production")
			}
		}
	}
	if v := str("TRUSTED_PROXIES", "0"); v != "0" {
		c.TrustedProxies = intv("TRUSTED_PROXIES", 0, &invalid)
	}

	switch c.PaymentProvider {
	case "dummy":
		c.DummyPaymentSecret = req("DUMMY_PAYMENT_SECRET")
	case "midtrans":
		c.MidtransServerKey = req("MIDTRANS_SERVER_KEY")
		c.MidtransProduction = boolv("MIDTRANS_PRODUCTION")
	default:
		invalid = append(invalid, "PAYMENT_PROVIDER harus dummy atau midtrans")
	}
	if c.ShippingProvider == "dummy" {
		c.DummyShippingSecret = req("DUMMY_SHIPPING_SECRET")
	} else {
		invalid = append(invalid, "SHIPPING_PROVIDER hanya mendukung dummy")
	}

	for _, o := range strings.Split(str("CORS_ALLOWED_ORIGINS", c.StoreURL+","+c.AdminURL), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSAllowedOrigins = append(c.CORSAllowedOrigins, o)
		}
	}

	var parts []string
	if len(missing) > 0 {
		parts = append(parts, "env wajib belum diisi: "+strings.Join(missing, ", "))
	}
	if len(invalid) > 0 {
		parts = append(parts, "env tidak valid: "+strings.Join(invalid, "; "))
	}
	if len(parts) > 0 {
		return Config{}, fmt.Errorf("%s", strings.Join(parts, "; "))
	}
	return c, nil
}
