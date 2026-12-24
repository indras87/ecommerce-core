package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/db/gen"
)

// auditLabels: satu label untuk setiap rute admin selain GET (diperiksa TestAuditLabelsCoverAllRoutes).
var auditLabels = map[string]string{
	"POST /api/admin/categories": "Membuat kategori", "PUT /api/admin/categories/{id}": "Mengubah kategori", "DELETE /api/admin/categories/{id}": "Menghapus kategori",
	"POST /api/admin/products": "Membuat produk", "PUT /api/admin/products/{id}": "Mengubah produk", "DELETE /api/admin/products/{id}": "Menghapus produk",
	"POST /api/admin/products/{id}/variants": "Menambah varian", "PUT /api/admin/variants/{id}": "Mengubah varian", "DELETE /api/admin/variants/{id}": "Menghapus varian",
	"POST /api/admin/inventory/variants/{id}/adjust": "Menyesuaikan stok",
	"POST /api/admin/vouchers":                       "Membuat voucher", "PUT /api/admin/vouchers/{id}": "Mengubah voucher", "DELETE /api/admin/vouchers/{id}": "Menghapus voucher",
	"POST /api/admin/banners": "Membuat banner", "PUT /api/admin/banners/{id}": "Mengubah banner", "DELETE /api/admin/banners/{id}": "Menghapus banner",
	"POST /api/admin/orders/{id}/shipment": "Membuat pengiriman", "POST /api/admin/orders/{id}/shipment/simulate-next": "Simulasi status kirim",
	"POST /api/admin/orders/{id}/refunds": "Refund pesanan", "POST /api/admin/orders/{id}/cancel-refund": "Batalkan dan refund pesanan",
	"POST /api/admin/users": "Membuat user", "DELETE /api/admin/users/{id}": "Menghapus user",
	"POST /api/admin/returns/{id}/approve": "Menyetujui retur", "POST /api/admin/returns/{id}/reject": "Menolak retur",
	"POST /api/admin/returns/{id}/receive": "Menerima barang retur", "POST /api/admin/returns/{id}/refund": "Refund retur",
	"PUT /api/admin/reviews/{id}/reply": "Membalas ulasan", "POST /api/admin/reviews/{id}/hide": "Menyembunyikan ulasan", "POST /api/admin/reviews/{id}/show": "Menampilkan ulasan",
}

// auditPayload menyimpan isi permintaan tanpa kata sandi; isi yang bukan objek JSON menjadi {}.
func auditPayload(body []byte) []byte {
	var m map[string]any
	if json.Unmarshal(body, &m) != nil || m == nil {
		return []byte(`{}`)
	}
	delete(m, "password")
	out, err := json.Marshal(m)
	if err != nil {
		return []byte(`{}`)
	}
	return out
}

// audit mencatat setiap permintaan admin selain GET yang berhasil, jadi rute baru otomatis ikut.
// Gagal mencatat hanya masuk log: pekerjaan admin tidak boleh gagal karenanya.
func audit(q *gen.Queries) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if q == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}
			body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20+1))
			r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), r.Body))
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			if s := ww.Status(); s != 0 && (s < 200 || s >= 300) {
				return
			}
			p, _ := auth.FromContext(r.Context())
			ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Second)
			defer cancel()
			if err := q.InsertAudit(ctx, gen.InsertAuditParams{AdminID: p.UserID, AdminEmail: p.Email,
				Action: r.Method + " " + chi.RouteContext(r.Context()).RoutePattern(), Target: chi.URLParam(r, "id"), Payload: auditPayload(body)}); err != nil {
				slog.Error("catat audit gagal", "path", r.URL.Path, "error", err)
			}
		})
	}
}

type auditJSON struct {
	ID         int64           `json:"id"`
	AdminEmail string          `json:"adminEmail"`
	Label      string          `json:"label"`
	Target     string          `json:"target"`
	Payload    json.RawMessage `json:"payload"`
	CreatedAt  time.Time       `json:"createdAt"`
}

func listAudit(q *gen.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset, err := ParsePage(r)
		if err != nil {
			WriteError(w, err)
			return
		}
		rows, err := q.ListAudit(r.Context(), gen.ListAuditParams{Lim: int32(limit), Off: int32(offset)})
		if err != nil {
			WriteError(w, err)
			return
		}
		total, err := q.CountAudit(r.Context())
		if err != nil {
			WriteError(w, err)
			return
		}
		items := make([]auditJSON, len(rows))
		for i, a := range rows {
			label := auditLabels[a.Action]
			if label == "" {
				label = a.Action
			}
			email := a.AdminEmail
			if email == "" {
				email = a.AdminID
			}
			items[i] = auditJSON{a.ID, email, label, a.Target, a.Payload, a.CreatedAt.Time.UTC()}
		}
		WriteJSON(w, http.StatusOK, NewPage(items, total))
	}
}
