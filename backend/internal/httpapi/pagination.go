package httpapi

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// Page adalah bentuk respons daftar. Items tidak pernah null.
type Page[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
}

func NewPage[T any](items []T, total int64) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, Total: total}
}

// ParsePage membaca limit (default 20, maks 100) dan offset (default 0).
func ParsePage(r *http.Request) (limit, offset int, err error) {
	limit, offset = defaultLimit, 0
	q := r.URL.Query()
	if v := q.Get("limit"); v != "" {
		limit, err = strconv.Atoi(v)
		if err != nil || limit < 1 || limit > maxLimit {
			return 0, 0, ErrBadRequest("invalid_pagination", "limit harus 1 sampai 100")
		}
	}
	if v := q.Get("offset"); v != "" {
		offset, err = strconv.Atoi(v)
		// Batas int32 menjaga parameter OFFSET query tetap muat di kolom integer Postgres.
		if err != nil || offset < 0 || offset > math.MaxInt32 {
			return 0, 0, ErrBadRequest("invalid_pagination", "offset harus 0 sampai 2147483647")
		}
	}
	return limit, offset, nil
}

// QueryText membaca parameter teks pencarian (q, search, category) dan memangkas spasi tepi.
// NUL atau UTF-8 tidak valid ditolak 400: Postgres tidak bisa menyimpannya sebagai parameter teks (500).
// Panjang dibatasi 100 karakter.
func QueryText(r *http.Request, key string) (string, error) {
	v := r.URL.Query().Get(key)
	if !utf8.ValidString(v) || strings.ContainsRune(v, 0) {
		return "", ErrValidation(key, "mengandung karakter tidak valid")
	}
	v = strings.TrimSpace(v)
	if utf8.RuneCountInString(v) > 100 {
		return "", ErrValidation(key, "maksimal 100 karakter")
	}
	return v, nil
}
