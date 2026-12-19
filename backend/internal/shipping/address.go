package shipping

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Address struct {
	RecipientName, Phone, Address, District, City, Province, PostalCode, AreaID string
}

// ValidationError menyebut nama field JSON yang salah.
type ValidationError struct{ Field, Message string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func isDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

// HasControl melaporkan apakah s berisi karakter kontrol (termasuk NUL, yang ditolak PostgreSQL pada kolom teks).
func HasControl(s string) bool { return strings.ContainsFunc(s, unicode.IsControl) }

// Validate memeriksa alamat sesuai aturan PLAN bagian 4. Error bertipe *ValidationError.
func (a Address) Validate() error {
	bad := func(field, msg string) error { return &ValidationError{field, msg} }
	between := func(field, v string, lo, hi int) error {
		if HasControl(v) {
			return bad(field, "tidak boleh berisi karakter kontrol")
		}
		if n := utf8.RuneCountInString(strings.TrimSpace(v)); n < lo || n > hi {
			return bad(field, "harus "+strconv.Itoa(lo)+" sampai "+strconv.Itoa(hi)+" karakter")
		}
		return nil
	}
	if err := between("recipientName", a.RecipientName, 2, 100); err != nil {
		return err
	}
	if !isDigits(a.Phone) || len(a.Phone) < 9 || len(a.Phone) > 15 ||
		!(strings.HasPrefix(a.Phone, "0") || strings.HasPrefix(a.Phone, "62")) {
		return bad("phone", "harus 9 sampai 15 digit dan diawali 0 atau 62")
	}
	for _, f := range []struct {
		name, v string
		lo, hi  int
	}{
		{"address", a.Address, 5, 255}, {"district", a.District, 2, 100},
		{"city", a.City, 2, 100}, {"province", a.Province, 2, 100},
	} {
		if err := between(f.name, f.v, f.lo, f.hi); err != nil {
			return err
		}
	}
	if len(a.PostalCode) != 5 || !isDigits(a.PostalCode) {
		return bad("postalCode", "harus 5 digit angka")
	}
	if utf8.RuneCountInString(a.AreaID) > 100 || HasControl(a.AreaID) {
		return bad("areaId", "maksimal 100 karakter dan tanpa karakter kontrol")
	}
	return nil
}
