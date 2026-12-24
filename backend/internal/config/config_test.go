package config

import (
	"strings"
	"testing"
)

var base = map[string]string{
	"DATABASE_URL": "postgres://x", "PUBLIC_BASE_URL": "http://localhost:8080",
	"STORE_URL": "http://localhost:4321", "ADMIN_URL": "http://localhost:4322",
	"CLERK_SECRET_KEY": "sk", "CLERK_WEBHOOK_SECRET": "whsec", "CLOUDINARY_CLOUD_NAME": "demo",
	"STORE_ORIGIN_CITY": "Bandung", "STORE_ORIGIN_POSTAL_CODE": "40111",
	"SMTP_HOST": "localhost", "SMTP_PORT": "1025", "SMTP_FROM": "Toko <a@b.c>",
	"DUMMY_PAYMENT_SECRET": "p", "DUMMY_SHIPPING_SECRET": "s",
}

func setup(t *testing.T, drop ...string) {
	t.Helper()
	for k, v := range base {
		t.Setenv(k, v)
	}
	for _, k := range []string{"CORS_ALLOWED_ORIGINS", "PAYMENT_PROVIDER", "SHIPPING_PROVIDER"} {
		t.Setenv(k, "")
	}
	for _, k := range drop {
		t.Setenv(k, "")
	}
}

func TestLoadOK(t *testing.T) {
	setup(t)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPAddr != ":8080" || c.LowStockThreshold != 5 || c.ReturnWindowDays != 7 || c.TrustedProxies != 0 || c.PaymentTTL.Minutes() != 30 {
		t.Fatalf("default salah: %+v", c)
	}
}

func TestLoadMissingRequired(t *testing.T) {
	tests := []struct {
		drop []string
	}{{[]string{"DATABASE_URL"}}, {[]string{"DATABASE_URL", "SMTP_FROM"}}}
	for _, tt := range tests {
		setup(t, tt.drop...)
		_, err := Load()
		if err == nil {
			t.Fatalf("harus error untuk %v", tt.drop)
		}
		for _, k := range tt.drop {
			if !strings.Contains(err.Error(), k) {
				t.Errorf("error %q tidak menyebut %s", err, k)
			}
		}
	}
}

func TestLoadDummySecretsConditional(t *testing.T) {
	setup(t, "DUMMY_PAYMENT_SECRET")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DUMMY_PAYMENT_SECRET") {
		t.Fatalf("harus menyebut DUMMY_PAYMENT_SECRET: %v", err)
	}
	setup(t, "DUMMY_SHIPPING_SECRET")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DUMMY_SHIPPING_SECRET") {
		t.Fatalf("harus menyebut DUMMY_SHIPPING_SECRET: %v", err)
	}
}

func TestLoadCORSDefault(t *testing.T) {
	setup(t)
	c, _ := Load()
	if len(c.CORSAllowedOrigins) != 2 || c.CORSAllowedOrigins[0] != base["STORE_URL"] || c.CORSAllowedOrigins[1] != base["ADMIN_URL"] {
		t.Fatalf("CORS default salah: %v", c.CORSAllowedOrigins)
	}
	t.Setenv("CORS_ALLOWED_ORIGINS", " http://a , http://b ")
	c, _ = Load()
	if len(c.CORSAllowedOrigins) != 2 || c.CORSAllowedOrigins[0] != "http://a" {
		t.Fatalf("CORS eksplisit salah: %v", c.CORSAllowedOrigins)
	}
}

func TestLoadRejectsUnknownProvider(t *testing.T) {
	setup(t)
	t.Setenv("PAYMENT_PROVIDER", "xendit")
	if _, err := Load(); err == nil {
		t.Fatal("provider tak dikenal harus ditolak")
	}
}

func TestLoadMidtrans(t *testing.T) {
	setup(t, "DUMMY_PAYMENT_SECRET")
	t.Setenv("PAYMENT_PROVIDER", "midtrans")
	t.Setenv("MIDTRANS_SERVER_KEY", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "MIDTRANS_SERVER_KEY") {
		t.Fatalf("harus menyebut MIDTRANS_SERVER_KEY: %v", err)
	}
	t.Setenv("MIDTRANS_SERVER_KEY", "kunci")
	if c, err := Load(); err != nil || c.MidtransServerKey != "kunci" || c.MidtransProduction {
		t.Fatalf("default harus sandbox: %v", err)
	}
	t.Setenv("MIDTRANS_PRODUCTION", "true")
	if c, err := Load(); err != nil || !c.MidtransProduction {
		t.Fatalf("produksi: %v", err)
	}
	t.Setenv("MIDTRANS_PRODUCTION", "ya")
	if _, err := Load(); err == nil {
		t.Fatal("nilai selain true/false harus ditolak")
	}
}

func TestLoadTrimsTrailingSlashFromURLs(t *testing.T) {
	setup(t)
	t.Setenv("PUBLIC_BASE_URL", "http://localhost:8080/")
	t.Setenv("STORE_URL", "http://localhost:4321//")
	t.Setenv("ADMIN_URL", "http://localhost:4322/")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.PublicBaseURL != "http://localhost:8080" || c.StoreURL != "http://localhost:4321" || c.AdminURL != "http://localhost:4322" {
		t.Fatalf("URL tidak dipangkas: %q %q %q", c.PublicBaseURL, c.StoreURL, c.AdminURL)
	}
	if c.CORSAllowedOrigins[0] != "http://localhost:4321" || c.CORSAllowedOrigins[1] != "http://localhost:4322" {
		t.Fatalf("CORS default harus dari URL yang sudah dipangkas: %v", c.CORSAllowedOrigins)
	}
}

func TestLoadRejectsBadNumbers(t *testing.T) {
	for key, bad := range map[string][]string{
		"PAYMENT_TTL":         {"30", "abc", "0s", "-5m"},
		"LOW_STOCK_THRESHOLD": {"abc", "0", "-1", "1.5"},
		"RETURN_WINDOW_DAYS":  {"abc", "0"},
		"TRUSTED_PROXIES":     {"abc", "-1", "1.5"},
		"SEED_ON_START":       {"ya"},
		"SHIPPING_PROVIDER":   {"jne"},
	} {
		for _, v := range bad {
			t.Run(key+"="+v, func(t *testing.T) {
				setup(t)
				t.Setenv(key, v)
				if _, err := Load(); err == nil || !strings.Contains(err.Error(), key) {
					t.Errorf("harus ditolak dan menyebut %s: %v", key, err)
				}
			})
		}
	}
	setup(t)
	t.Setenv("PAYMENT_TTL", "45m")
	t.Setenv("LOW_STOCK_THRESHOLD", "9")
	if c, err := Load(); err != nil || c.PaymentTTL.Minutes() != 45 || c.LowStockThreshold != 9 {
		t.Errorf("%+v %v", c, err)
	}
}

func TestProductionRefusesUnsafeConfig(t *testing.T) {
	setup(t)
	t.Setenv("APP_ENV", "production")
	t.Setenv("SEED_ON_START", "true")
	_, err := Load()
	for _, name := range []string{"PAYMENT_PROVIDER", "SHIPPING_PROVIDER", "SEED_ON_START", "PUBLIC_BASE_URL", "STORE_URL", "ADMIN_URL"} {
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("harus menyebut %s: %v", name, err)
		}
	}
	setup(t)
	t.Setenv("APP_ENV", "staging")
	if _, err := Load(); err != nil {
		t.Errorf("staging: %v", err)
	}
}
