package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	svix "github.com/svix/svix-webhooks/go"

	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/mail"
)

type clerkEvent struct {
	Type string `json:"type"`
	Data struct {
		FirstName             string `json:"first_name"`
		PrimaryEmailAddressID string `json:"primary_email_address_id"`
		EmailAddresses        []struct {
			ID           string `json:"id"`
			EmailAddress string `json:"email_address"`
		} `json:"email_addresses"`
	} `json:"data"`
}

// clerkWebhook memverifikasi tanda tangan Svix pada body mentah, mencatat svix-id di webhook_events
// (duplikat dibalas 200 tanpa email) dan mengirim email selamat datang untuk user.created.
func clerkWebhook(q *gen.Queries, wh *svix.Webhook, mailer mail.Mailer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			WriteError(w, ErrBadRequest("invalid_body", "Body tidak dapat dibaca"))
			return
		}
		if err := wh.Verify(payload, r.Header); err != nil {
			WriteError(w, ErrBadRequest("invalid_signature", "Tanda tangan tidak valid"))
			return
		}
		var ev clerkEvent
		if err := json.Unmarshal(payload, &ev); err != nil {
			WriteError(w, ErrBadRequest("invalid_notification", "Event tidak valid"))
			return
		}
		ok := map[string]string{"status": "ok"}
		if ev.Type != "user.created" {
			WriteJSON(w, http.StatusOK, ok)
			return
		}
		email := ""
		for _, a := range ev.Data.EmailAddresses {
			if a.ID == ev.Data.PrimaryEmailAddressID {
				email = strings.TrimSpace(a.EmailAddress)
			}
		}
		id := r.Header.Get("svix-id")
		n, err := q.InsertWebhookEvent(r.Context(), id)
		if err != nil {
			WriteError(w, err)
			return
		}
		if n == 0 {
			WriteJSON(w, http.StatusOK, ok)
			return
		}
		if email == "" {
			slog.Warn("webhook Clerk user.created tanpa email utama", "svixId", id)
			WriteJSON(w, http.StatusOK, ok)
			return
		}
		if mailer != nil {
			if err := mailer.Send(r.Context(), mail.Welcome(email, ev.Data.FirstName)); err != nil {
				slog.Error("kirim email selamat datang gagal", "error", err)
				// Hapus catatan agar Svix mengirim ulang event ini.
				if derr := q.DeleteWebhookEvent(context.WithoutCancel(r.Context()), id); derr != nil {
					slog.Error("hapus webhook_events gagal", "error", derr)
				}
				WriteError(w, err)
				return
			}
		}
		WriteJSON(w, http.StatusOK, ok)
	}
}
