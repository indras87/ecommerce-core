// Command api adalah satu-satunya tempat wiring: config, pool, provider, router, dan shutdown.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	svix "github.com/svix/svix-webhooks/go"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/config"
	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/httpapi"
	"ecommerce-core/backend/internal/jobs"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	paydummy "ecommerce-core/backend/internal/payment/dummy"
	"ecommerce-core/backend/internal/payment/midtrans"
	"ecommerce-core/backend/internal/refund"
	"ecommerce-core/backend/internal/report"
	"ecommerce-core/backend/internal/returns"
	"ecommerce-core/backend/internal/seed"
	"ecommerce-core/backend/internal/shipping"
	shipdummy "ecommerce-core/backend/internal/shipping/dummy"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api berhenti dengan error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Subcommand migrate hanya butuh DATABASE_URL, jadi dicek sebelum config.Load.
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		url := os.Getenv("DATABASE_URL")
		if url == "" {
			return errors.New("DATABASE_URL belum diisi")
		}
		if err := db.Migrate(ctx, url); err != nil {
			return err
		}
		slog.Info("migrasi selesai")
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := db.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if cfg.SeedOnStart {
		if err := seed.Run(ctx, pool); err != nil {
			return err
		}
		slog.Info("data contoh siap")
	}

	if cfg.SentryDSN != "" {
		send, err := report.Sentry(cfg.SentryDSN)
		if err != nil {
			return err
		}
		slog.SetDefault(slog.New(report.Handler(slog.NewTextHandler(os.Stderr, nil), send)))
	}

	verifier := auth.NewClerkVerifier(cfg.ClerkSecretKey, cfg.CORSAllowedOrigins)
	clerkHook, err := svix.NewWebhook(cfg.ClerkWebhookSecret)
	if err != nil {
		return fmt.Errorf("CLERK_WEBHOOK_SECRET tidak valid: %w", err)
	}

	// WIRING: provider dipilih di sini
	var (
		payProv  payment.Provider
		payPages http.Handler
	)
	switch cfg.PaymentProvider {
	case "dummy":
		p := paydummy.New(cfg.DummyPaymentSecret, cfg.PublicBaseURL, cfg.StoreURL, cfg.PublicBaseURL+"/webhooks/payments/dummy")
		payProv, payPages = p, p.Handler()
	case "midtrans":
		payProv = midtrans.New(cfg.MidtransServerKey, cfg.MidtransProduction)
	default:
		return fmt.Errorf("PAYMENT_PROVIDER %q tidak dikenal", cfg.PaymentProvider)
	}
	var shipProv shipping.Provider
	switch cfg.ShippingProvider {
	case "dummy":
		shipProv = shipdummy.New(cfg.DummyShippingSecret, cfg.PublicBaseURL+"/webhooks/shipping/dummy")
	default:
		return fmt.Errorf("SHIPPING_PROVIDER %q tidak dikenal", cfg.ShippingProvider)
	}

	var shipSim shipping.Simulator // hanya provider dummy yang punya simulasi
	if cfg.ShippingProvider == "dummy" {
		shipSim, _ = shipProv.(shipping.Simulator)
	}

	mailer := mail.NewSMTP(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom)
	origin := shipping.Origin{City: cfg.StoreOriginCity, PostalCode: cfg.StoreOriginPostalCode}
	orders := order.NewService(pool, time.Now, cfg.PaymentTTL)
	orders.Shipping, orders.Origin, orders.Mailer, orders.ReturnWindowDays = shipProv, origin, mailer, cfg.ReturnWindowDays
	orders.StoreURL = cfg.StoreURL

	refunds := refund.NewService(pool, payProv, mailer)
	returnSvc := returns.NewService(pool, time.Now, mailer, cfg.ReturnWindowDays, cfg.CloudinaryCloudName, refunds)

	expirer := &jobs.Expirer{Pool: pool, Orders: orders, Clock: time.Now}
	expireDone := make(chan struct{})
	go func() {
		defer close(expireDone)
		expirer.Start(ctx, time.Minute)
	}()

	restock := &jobs.Restock{Pool: pool, Mailer: mailer, StoreURL: cfg.StoreURL, Clock: time.Now}
	restockDone := make(chan struct{})
	go func() {
		defer close(restockDone)
		restock.Start(ctx, time.Minute)
	}()

	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: httpapi.NewRouter(httpapi.Deps{Pool: pool, CORSOrigins: cfg.CORSAllowedOrigins, Verifier: verifier, LowStockThreshold: cfg.LowStockThreshold,
			Shipping: shipProv, ShippingSimulator: shipSim, StoreOrigin: origin,
			Payment: payProv, PaymentPages: payPages, StoreURL: cfg.StoreURL, Orders: orders, Refunds: refunds, Returns: returnSvc, CloudinaryCloud: cfg.CloudinaryCloudName, Users: auth.NewClerkDirectory(), ClerkWebhook: clerkHook, Mailer: mailer, RateLimit: true, Audit: true, TrustedProxies: cfg.TrustedProxies}),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("api berjalan", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutdown dimulai")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	<-restockDone
	<-expireDone // ctx sudah batal; tunggu job selesai sebelum pool ditutup
	return err
}
