package order

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

// CleanText memangkas spasi tepi dan menolak UTF-8 tidak valid atau NUL (Postgres menolaknya sebagai 500);
// panjang dihitung dalam karakter dan harus di antara min dan max.
func CleanText(field, v string, min, max int) (string, error) {
	v = strings.TrimSpace(v)
	if !utf8.ValidString(v) || strings.ContainsRune(v, 0) {
		return "", invalid(field, "mengandung karakter tidak valid")
	}
	if n := utf8.RuneCountInString(v); n < min || n > max {
		return "", invalid(field, fmt.Sprintf("harus %d sampai %d karakter", min, max))
	}
	return v, nil
}

// ValidPhoto melaporkan apakah raw adalah gambar di akun Cloudinary toko ini.
func ValidPhoto(cloud, raw string) bool {
	if cloud == "" || len(raw) > 500 || !strings.HasPrefix(raw, "https://res.cloudinary.com/"+cloud+"/") {
		return false
	}
	u, err := url.Parse(raw)
	// Host persis, tanpa userinfo, dan tanpa spasi atau karakter kontrol.
	return err == nil && u.Scheme == "https" && u.Host == "res.cloudinary.com" && u.User == nil &&
		!strings.ContainsFunc(raw, func(r rune) bool { return r <= ' ' || r == 0x7f })
}

// ReviewerName menyingkat nama pelanggan untuk ulasan: "Rani Putri" menjadi "Rani P.".
func ReviewerName(full string) string {
	parts := strings.Fields(full)
	switch len(parts) {
	case 0:
		return "Pembeli"
	case 1:
		return parts[0]
	}
	last, _ := utf8.DecodeRuneInString(parts[len(parts)-1])
	return parts[0] + " " + strings.ToUpper(string(last)) + "."
}
