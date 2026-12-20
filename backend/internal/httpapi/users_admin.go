package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"ecommerce-core/backend/internal/auth"
)

type userAdminHandler struct{ dir auth.Directory }

type userJSON struct {
	ID        string    `json:"id"`
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	Admin     bool      `json:"admin"`
}

// toUserJSON tidak memuat field password (tidak ada di auth.User).
func toUserJSON(u auth.User) userJSON {
	return userJSON{u.ID, u.FirstName, u.LastName, u.Username, u.Email, u.CreatedAt.UTC(), u.Admin}
}

func userError(err error) error {
	var rej *auth.RejectedError
	switch {
	case errors.Is(err, auth.ErrUserNotFound):
		return ErrNotFound("User tidak ditemukan")
	case errors.As(err, &rej):
		return ErrBadRequest("user_rejected", "Ditolak penyedia identitas: "+rej.Message)
	}
	slog.Error("penyedia identitas gagal", "error", err)
	return &APIError{http.StatusBadGateway, "directory_error", "Penyedia identitas tidak dapat dihubungi", nil}
}

func (h *userAdminHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := ParsePage(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	users, total, err := h.dir.List(r.Context(), limit, offset)
	if err != nil {
		WriteError(w, userError(err))
		return
	}
	items := make([]userJSON, len(users))
	for i, u := range users {
		items[i] = toUserJSON(u)
	}
	WriteJSON(w, http.StatusOK, NewPage(items, total))
}

// userID membaca id user (string) dari path; id kosong atau berisi karakter di luar [A-Za-z0-9_] dianggap tidak ada.
func userID(r *http.Request) (string, error) {
	id := chi.URLParam(r, "id")
	if id == "" || len(id) > 100 || strings.ContainsFunc(id, func(c rune) bool {
		return !(c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z')
	}) {
		return "", ErrNotFound("User tidak ditemukan")
	}
	return id, nil
}

func (h *userAdminHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := userID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	u, err := h.dir.Get(r.Context(), id)
	if err != nil {
		WriteError(w, userError(err))
		return
	}
	WriteJSON(w, http.StatusOK, toUserJSON(u))
}

func textField(field, v string, min, max int) (string, error) {
	v = strings.TrimSpace(v)
	if !utf8.ValidString(v) || strings.ContainsFunc(v, func(c rune) bool { return c < ' ' || c == 0x7f }) {
		return "", ErrValidation(field, "mengandung karakter tidak valid")
	}
	if n := utf8.RuneCountInString(v); n < min || n > max {
		return "", ErrValidation(field, "harus "+strconv.Itoa(min)+" sampai "+strconv.Itoa(max)+" karakter")
	}
	return v, nil
}

func (h *userAdminHandler) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FirstName    string   `json:"firstName"`
		LastName     string   `json:"lastName"`
		Username     string   `json:"username"`
		EmailAddress []string `json:"emailAddress"`
		Password     string   `json:"password"`
	}
	if err := DecodeJSON(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	var c auth.CreateUser
	var err error
	if c.FirstName, err = textField("firstName", body.FirstName, 2, 50); err != nil {
		WriteError(w, err)
		return
	}
	if c.LastName, err = textField("lastName", body.LastName, 2, 50); err != nil {
		WriteError(w, err)
		return
	}
	if c.Username, err = textField("username", body.Username, 2, 50); err != nil {
		WriteError(w, err)
		return
	}
	// Password tidak dipangkas dan tidak pernah di-log; hanya panjang (karakter) yang dicek.
	if n := utf8.RuneCountInString(body.Password); !utf8.ValidString(body.Password) || n < 8 || n > 50 || strings.ContainsRune(body.Password, 0) {
		WriteError(w, ErrValidation("password", "harus 8 sampai 50 karakter"))
		return
	}
	c.Password = body.Password
	if len(body.EmailAddress) != 1 {
		WriteError(w, ErrValidation("emailAddress", "harus berisi tepat satu email"))
		return
	}
	email := strings.TrimSpace(body.EmailAddress[0])
	if a, perr := mail.ParseAddress(email); perr != nil || a.Address != email || len(email) > 254 || !strings.Contains(email[strings.LastIndex(email, "@"):], ".") {
		WriteError(w, ErrValidation("emailAddress", "format email tidak valid"))
		return
	}
	c.Email = email
	u, err := h.dir.Create(r.Context(), c)
	if err != nil {
		WriteError(w, userError(err))
		return
	}
	WriteJSON(w, http.StatusCreated, toUserJSON(u))
}

func (h *userAdminHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := userID(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	if p, _ := auth.FromContext(r.Context()); p.UserID == id {
		WriteError(w, ErrConflict("cannot_delete_self", "Admin tidak bisa menghapus akunnya sendiri"))
		return
	}
	if err := h.dir.Delete(r.Context(), id); err != nil {
		WriteError(w, userError(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
