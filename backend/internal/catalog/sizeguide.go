package catalog

import (
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// validateSizeGuide: kosong, atau baris judul plus 1–30 baris ukuran dengan jumlah kolom sama (2–8).
// Aturan yang sama ada di web/shared/src/sizeGuide.ts.
func validateSizeGuide(s string) error {
	bad := func(msg string) error { return &ValidationError{"sizeGuide", msg} }
	if utf8.RuneCountInString(s) > 2000 || strings.ContainsRune(s, 0) {
		return bad("maksimal 2000 karakter")
	}
	cols, lines := 0, 0
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		sep := ";"
		if strings.Contains(line, "\t") {
			sep = "\t"
		}
		n := len(strings.Split(strings.TrimRight(line, "\r"), sep))
		if cols == 0 {
			cols = n
		}
		if n != cols || n < 2 || n > 8 {
			return bad("tiap baris harus punya 2 sampai 8 kolom dengan jumlah yang sama")
		}
		lines++
	}
	if lines == 1 || lines > 31 {
		return bad("isi baris judul dan 1 sampai 30 baris ukuran")
	}
	return nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func sizeGuideParam(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
