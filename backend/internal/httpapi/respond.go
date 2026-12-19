// Package httpapi berisi router, helper respons dan semua handler HTTP.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// APIError adalah error yang aman ditampilkan ke client.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

func ErrBadRequest(code, msg string) *APIError { return &APIError{http.StatusBadRequest, code, msg} }
func ErrNotFound(msg string) *APIError         { return &APIError{http.StatusNotFound, "not_found", msg} }
func ErrConflict(code, msg string) *APIError   { return &APIError{http.StatusConflict, code, msg} }
func ErrUnprocessable(code, msg string) *APIError {
	return &APIError{http.StatusUnprocessableEntity, code, msg}
}

// ErrValidation menghasilkan 400 validation_error dengan pesan "field: pesan".
func ErrValidation(field, msg string) *APIError {
	return ErrBadRequest("validation_error", field+": "+msg)
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		if err := json.NewEncoder(w).Encode(v); err != nil {
			slog.Error("tulis respons gagal", "error", err)
		}
	}
}

// WriteError menulis error seragam. Error selain *APIError menjadi 500 generik; detail hanya ke log.
func WriteError(w http.ResponseWriter, err error) {
	var ae *APIError
	if !errors.As(err, &ae) {
		slog.Error("error internal", "error", err)
		ae = &APIError{http.StatusInternalServerError, "internal_error", "Terjadi kesalahan pada server"}
	}
	WriteJSON(w, ae.Status, map[string]any{"error": map[string]string{"code": ae.Code, "message": ae.Message}})
}

// DecodeJSON membaca body JSON (maks 1 MB, field tak dikenal ditolak).
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return ErrBadRequest("invalid_json", "Body JSON tidak valid")
	}
	return nil
}
