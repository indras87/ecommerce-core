package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	svix "github.com/svix/svix-webhooks/go"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/payment"
	"ecommerce-core/backend/internal/refund"
	"ecommerce-core/backend/internal/returns"
	"ecommerce-core/backend/internal/review"
	"ecommerce-core/backend/internal/shipping"
)

// Deps berisi dependensi handler. Field ditambah di task berikutnya.
type Deps struct {
	Pool        *pgxpool.Pool
	CORSOrigins []string
	Verifier    auth.Verifier
	// LowStockThreshold: varian dengan stok <= nilai ini dianggap menipis.
	LowStockThreshold int
	Shipping          shipping.Provider
	// ShippingSimulator diisi main.go hanya saat SHIPPING_PROVIDER=dummy; nil berarti rute simulasi tidak ada.
	ShippingSimulator shipping.Simulator
	StoreOrigin       shipping.Origin
	Payment           payment.Provider
	PaymentPages      http.Handler // halaman bayar provider dummy; nil jika bukan dummy
	StoreURL          string
	Orders            *order.Service
	Refunds           *refund.Service
	Returns           *returns.Service
	// CloudinaryCloud membatasi foto ulasan ke akun Cloudinary toko ini.
	CloudinaryCloud string
	Users           auth.Directory
	// ClerkWebhook memverifikasi webhook Clerk; nil berarti rute /webhooks/clerk tidak dipasang.
	ClerkWebhook *svix.Webhook
	Mailer       mail.Mailer
	// Clock dipakai statistik dan pembatas permintaan; nil berarti time.Now.
	Clock func() time.Time
	// RateLimit menyalakan pembatas permintaan berulang.
	RateLimit bool
	// Audit mencatat perubahan oleh admin.
	Audit bool
	// TrustedProxies adalah jumlah proxy di depan API; 0 berarti alamat pengunjung tidak dibaca.
	TrustedProxies int
}

func contextWithTimeout(r *http.Request, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), d)
}

func NewRouter(deps Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, requestLogger, recoverer)
	if deps.TrustedProxies > 0 {
		r.Use(middleware.ClientIPFromXFFTrustedProxies(deps.TrustedProxies))
	}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: deps.CORSOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) { WriteError(w, ErrNotFound("Rute tidak ditemukan")) })
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		WriteError(w, &APIError{http.StatusMethodNotAllowed, "method_not_allowed", "Metode tidak diizinkan", nil})
	})
	r.Get("/health", health(deps.Pool))

	svc := catalog.NewService(deps.Pool)
	if deps.Clock != nil {
		svc.Clock = deps.Clock
	}
	categories := &categoryHandler{svc: svc}
	products := &productAdminHandler{svc: svc}
	reviews := &reviewHandler{svc: &review.Service{Pool: deps.Pool, CloudinaryCloud: deps.CloudinaryCloud}}
	publicProducts := &productPublicHandler{svc: svc, reviews: reviews.svc}
	cart := &cartHandler{svc: svc}
	inv := &inventoryAdminHandler{pool: deps.Pool, q: gen.New(deps.Pool), threshold: deps.LowStockThreshold}
	vouchers := &voucherHandler{q: gen.New(deps.Pool), svc: svc}
	vouchersAdmin := &voucherAdminHandler{q: gen.New(deps.Pool)}
	banners := &bannerHandler{q: gen.New(deps.Pool)}
	shippingRates := &shippingHandler{svc: svc, prov: deps.Shipping, origin: deps.StoreOrigin}
	userOrders := &userOrdersHandler{orders: deps.Orders, provider: deps.Payment}
	adminOrders := &adminOrdersHandler{orders: deps.Orders}
	clock := deps.Clock
	if clock == nil {
		clock = time.Now
	}
	stats := &statsAdminHandler{q: gen.New(deps.Pool), clock: clock, threshold: deps.LowStockThreshold}
	shipments := &shipmentAdminHandler{orders: deps.Orders, prov: deps.Shipping, origin: deps.StoreOrigin, sim: deps.ShippingSimulator}
	userReturns := &returnsUserHandler{svc: deps.Returns}
	users := &userAdminHandler{dir: deps.Users}
	adminReturns := &returnsAdminHandler{svc: deps.Returns}
	refunds := &refundAdminHandler{refunds: deps.Refunds}
	checkout := &checkoutHandler{orders: deps.Orders, provider: deps.Payment, storeURL: deps.StoreURL}
	if deps.PaymentPages != nil {
		r.Mount("/dummy/payments", deps.PaymentPages)
	}
	if deps.Payment != nil && deps.Orders != nil {
		r.Post("/webhooks/payments/"+deps.Payment.Name(), paymentWebhook(deps.Orders, deps.Refunds, deps.Payment))
	}
	if deps.Shipping != nil && deps.Orders != nil {
		r.Post("/webhooks/shipping/"+deps.Shipping.Name(), shippingWebhook(deps.Orders, deps.Shipping))
	}
	if deps.ClerkWebhook != nil {
		r.Post("/webhooks/clerk", clerkWebhook(gen.New(deps.Pool), deps.ClerkWebhook, deps.Mailer))
	}
	// Pembatas per rute; nil (RateLimit mati) meneruskan semua permintaan.
	perMinute := func(n int) *limiter {
		if !deps.RateLimit {
			return nil
		}
		return newLimiter(n, time.Minute, clock)
	}
	sends := limitBy(perMinute(20), byUser) // retur, ulasan, dan resi balik dihitung bersama
	r.Route("/api", func(r chi.Router) {
		r.Get("/categories", categories.list)
		r.Get("/products", publicProducts.list)
		r.Get("/products/{id}", publicProducts.get)
		r.With(limitBy(perMinute(120), byIP)).Get("/products/{id}/reviews", reviews.list)
		r.Get("/banners", banners.list(true))
		r.With(limitBy(perMinute(120), byIP)).Post("/cart/validate", cart.validate)
		r.With(RequireUser(deps.Verifier), limitBy(perMinute(10), byUser), limitBy(perMinute(30), byIP)).Post("/vouchers/check", vouchers.check)
		r.With(RequireUser(deps.Verifier), limitBy(perMinute(30), byUser)).Post("/shipping/rates", shippingRates.rates)
		r.With(RequireUser(deps.Verifier), limitBy(perMinute(10), byUser)).Post("/checkout", checkout.checkout)
		r.With(RequireUser(deps.Verifier)).Get("/addresses", listAddresses(gen.New(deps.Pool)))
		wish := &wishlistHandler{q: gen.New(deps.Pool), svc: svc}
		r.With(RequireUser(deps.Verifier)).Get("/wishlist", wish.list)
		r.With(RequireUser(deps.Verifier)).Get("/wishlist/{id}", wish.get)
		r.With(RequireUser(deps.Verifier)).Put("/wishlist/{id}", wish.put)
		r.With(RequireUser(deps.Verifier)).Delete("/wishlist/{id}", wish.remove)
		r.With(RequireUser(deps.Verifier)).Post("/stock-alerts", addStockAlert(gen.New(deps.Pool)))
		r.With(RequireUser(deps.Verifier)).Get("/orders", userOrders.list)
		r.With(RequireUser(deps.Verifier)).Get("/orders/{id}", userOrders.get)
		r.With(RequireUser(deps.Verifier)).Get("/orders/{id}/payment", userOrders.payment)
		r.With(RequireUser(deps.Verifier), sends).Post("/orders/{id}/returns", userReturns.submit)
		r.With(RequireUser(deps.Verifier), sends).Put("/orders/{id}/reviews", reviews.submit)
		r.With(RequireUser(deps.Verifier)).Get("/returns", userReturns.list)
		r.With(RequireUser(deps.Verifier)).Get("/returns/{id}", userReturns.get)
		r.With(RequireUser(deps.Verifier)).Post("/returns/{id}/cancel", userReturns.cancel)
		r.With(RequireUser(deps.Verifier), sends).Post("/returns/{id}/ship-back", userReturns.shipBack)
		r.Route("/admin", func(r chi.Router) {
			r.Use(RequireAdmin(deps.Verifier))
			if deps.Audit {
				r.Use(audit(gen.New(deps.Pool)))
			}
			r.Get("/audit", listAudit(gen.New(deps.Pool)))
			r.Post("/categories", categories.create)
			r.Put("/categories/{id}", categories.update)
			r.Delete("/categories/{id}", categories.delete)
			r.Post("/products", products.create)
			r.Get("/products", products.list)
			r.Get("/products/{id}", products.get)
			r.Put("/products/{id}", products.update)
			r.Delete("/products/{id}", products.delete)
			r.Post("/products/{id}/variants", products.addVariant)
			r.Put("/variants/{id}", products.updateVariant)
			r.Get("/inventory/variants", inv.listVariants)
			r.Get("/inventory/low-stock", inv.lowStock)
			r.Get("/inventory/movements", inv.movements)
			r.Post("/inventory/variants/{id}/adjust", inv.adjust)
			r.Delete("/variants/{id}", products.deleteVariant)
			r.Get("/vouchers", vouchersAdmin.list)
			r.Get("/vouchers/{id}", vouchersAdmin.get)
			r.Post("/vouchers", vouchersAdmin.create)
			r.Put("/vouchers/{id}", vouchersAdmin.update)
			r.Delete("/vouchers/{id}", vouchersAdmin.delete)
			r.Get("/banners", banners.list(false))
			r.Get("/banners/{id}", banners.get)
			r.Post("/banners", banners.create)
			r.Put("/banners/{id}", banners.update)
			r.Delete("/banners/{id}", banners.delete)
			r.Get("/stats/orders-chart", stats.ordersChart)
			r.Get("/dashboard", stats.dashboard)
			r.Get("/counts", stats.counts)
			r.Get("/orders", adminOrders.list)
			r.Get("/orders/export", exportOrders(gen.New(deps.Pool), clock))
			r.Get("/orders/{id}", adminOrders.get)
			r.Post("/orders/{id}/shipment", shipments.create)
			r.Get("/users", users.list)
			r.Get("/users/{id}", users.get)
			r.Post("/users", users.create)
			r.Delete("/users/{id}", users.delete)
			r.Get("/returns", adminReturns.list)
			r.Get("/returns/{id}", adminReturns.get)
			r.Post("/returns/{id}/approve", adminReturns.approve())
			r.Post("/returns/{id}/reject", adminReturns.reject())
			r.Post("/returns/{id}/receive", adminReturns.receive)
			r.Post("/returns/{id}/refund", adminReturns.refund)
			r.Get("/reviews", reviews.listAdmin)
			r.Get("/reviews/{id}", reviews.getAdmin)
			r.Put("/reviews/{id}/reply", reviews.reply)
			r.Post("/reviews/{id}/hide", reviews.setHidden(true))
			r.Post("/reviews/{id}/show", reviews.setHidden(false))
			r.Post("/orders/{id}/refunds", refunds.create)
			r.Post("/orders/{id}/cancel-refund", refunds.cancel)
			if deps.ShippingSimulator != nil {
				r.Post("/orders/{id}/shipment/simulate-next", shipments.simulateNext)
			}
		})
	})
	return r
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		status := ww.Status()
		if status == 0 {
			status = http.StatusOK
		}
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", status, "duration", time.Since(start))
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler {
					panic(p)
				}
				slog.Error("panic di handler", "panic", p, "stack", string(debug.Stack()))
				WriteError(w, &APIError{http.StatusInternalServerError, "internal_error", "Terjadi kesalahan pada server", nil})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
