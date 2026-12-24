// Package banner mengelola isi banner store: tiap slot punya letak tetap, admin mengatur isinya.
package banner

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db/gen"
)

var ErrNotFound = errors.New("banner: not found")

// ValidationError menunjuk field input admin yang salah.
type ValidationError struct{ Field, Message string }

// now menentukan promo yang berlaku untuk harga di banner.
func now() pgtype.Timestamptz { return pgtype.Timestamptz{Time: time.Now(), Valid: true} }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

// required adalah daftar slot beserta field yang wajib diisi.
// Daftar slot yang sama harus ada di web/shared (BANNER_SLOTS).
var required = map[string][]string{
	"announcement": {"title"},
	"info":         {"title"},
	"hero":         {"title", "imageUrl"},
	"voucher":      {"title", "label"},
	"highlight":    {"title", "imageUrl"},
	"discount":     {"title"},
	"weekend":      {"title", "imageUrl", "image2Url"},
	"arrival":      {"title", "imageUrl", "image2Url"},
	"complement":   {"title", "imageUrl"},
	"gallery":      {"imageUrl", "imageAlt"},
}

// Input adalah isi banner yang diatur admin. Tag JSON dipakai langsung oleh handler.
type Input struct {
	Slot         string `json:"slot"`
	Heading      string `json:"heading"`
	Label        string `json:"label"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	ImageURL     string `json:"imageUrl"`
	Image2URL    string `json:"image2Url"`
	ImageAlt     string `json:"imageAlt"`
	ButtonLabel  string `json:"buttonLabel"`
	LinkURL      string `json:"linkUrl"`
	Button2Label string `json:"button2Label"`
	Link2URL     string `json:"link2Url"`
	ProductID    *int64 `json:"productId"`
	SortOrder    int    `json:"sortOrder"`
	IsActive     *bool  `json:"isActive"` // kosong = aktif
}

type textField struct {
	name  string
	value *string
	max   int
}

func (in *Input) texts() []textField {
	return []textField{
		{"heading", &in.Heading, 60}, {"label", &in.Label, 60}, {"title", &in.Title, 80}, {"body", &in.Body, 200},
		{"imageAlt", &in.ImageAlt, 150}, {"buttonLabel", &in.ButtonLabel, 30}, {"button2Label", &in.Button2Label, 30},
		{"imageUrl", &in.ImageURL, 2048}, {"image2Url", &in.Image2URL, 2048}, {"linkUrl", &in.LinkURL, 500}, {"link2Url", &in.Link2URL, 500},
	}
}

// Validate merapikan spasi lalu memeriksa isi sesuai slot.
func (in *Input) Validate() error {
	need, ok := required[in.Slot]
	if !ok {
		return &ValidationError{"slot", "slot tidak dikenal"}
	}
	values := map[string]string{}
	for _, f := range in.texts() {
		*f.value = strings.TrimSpace(*f.value)
		if utf8.RuneCountInString(*f.value) > f.max {
			return &ValidationError{f.name, "terlalu panjang"}
		}
		values[f.name] = *f.value
	}
	for _, name := range need {
		if values[name] == "" {
			return &ValidationError{name, "wajib diisi"}
		}
	}
	for _, name := range []string{"imageUrl", "image2Url"} {
		if v := values[name]; v != "" && !validHTTPS(v) {
			return &ValidationError{name, "URL gambar harus diawali https://"}
		}
	}
	for _, name := range []string{"linkUrl", "link2Url"} {
		if v := values[name]; v != "" && !validLink(v) {
			return &ValidationError{name, "tautan harus diawali / atau https://"}
		}
	}
	if in.ButtonLabel != "" && in.LinkURL == "" && in.ProductID == nil {
		return &ValidationError{"linkUrl", "tombol butuh tautan atau produk"}
	}
	if in.Button2Label != "" && in.Link2URL == "" {
		return &ValidationError{"link2Url", "tombol kedua butuh tautan"}
	}
	if in.SortOrder < 0 || in.SortOrder > 9999 {
		return &ValidationError{"sortOrder", "harus 0 sampai 9999"}
	}
	return nil
}

func clean(s string) bool {
	return !strings.ContainsRune(s, '\\') && !strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) })
}

func validHTTPS(s string) bool {
	u, err := url.Parse(s)
	return err == nil && clean(s) && u.Scheme == "https" && u.Host != "" && u.User == nil
}

// validLink menerima path di store ("/products") atau https. "//situs" ditolak karena keluar dari store.
func validLink(s string) bool {
	if strings.HasPrefix(s, "/") {
		return clean(s) && !strings.HasPrefix(s, "//")
	}
	return validHTTPS(s)
}

// List mengembalikan banner terurut slot lalu urutan tampil.
func List(ctx context.Context, q *gen.Queries, onlyActive bool) ([]gen.ListBannersRow, error) {
	return q.ListBanners(ctx, gen.ListBannersParams{OnlyActive: onlyActive, At: now()})
}

func Get(ctx context.Context, q *gen.Queries, id int64) (gen.ListBannersRow, error) {
	rows, err := q.ListBanners(ctx, gen.ListBannersParams{ID: id, At: now()})
	if err != nil {
		return gen.ListBannersRow{}, err
	}
	if id == 0 || len(rows) == 0 {
		return gen.ListBannersRow{}, ErrNotFound
	}
	return rows[0], nil
}

func (in Input) params() gen.InsertBannerParams {
	p := gen.InsertBannerParams{
		Slot: in.Slot, Heading: in.Heading, Label: in.Label, Title: in.Title, Body: in.Body, ImageUrl: in.ImageURL,
		Image2Url: in.Image2URL, ImageAlt: in.ImageAlt, ButtonLabel: in.ButtonLabel, LinkUrl: in.LinkURL,
		Button2Label: in.Button2Label, Link2Url: in.Link2URL, SortOrder: int32(in.SortOrder),
		IsActive: in.IsActive == nil || *in.IsActive,
	}
	if in.ProductID != nil {
		p.ProductID = pgtype.Int8{Int64: *in.ProductID, Valid: true}
	}
	return p
}

func productError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return &ValidationError{"productId", "produk tidak ditemukan"}
	}
	return err
}

func Create(ctx context.Context, q *gen.Queries, in Input) (gen.ListBannersRow, error) {
	if err := in.Validate(); err != nil {
		return gen.ListBannersRow{}, err
	}
	id, err := q.InsertBanner(ctx, in.params())
	if err != nil {
		return gen.ListBannersRow{}, productError(err)
	}
	return Get(ctx, q, id)
}

func Update(ctx context.Context, q *gen.Queries, id int64, in Input) (gen.ListBannersRow, error) {
	if err := in.Validate(); err != nil {
		return gen.ListBannersRow{}, err
	}
	p := in.params()
	n, err := q.UpdateBanner(ctx, gen.UpdateBannerParams{
		ID: id, Slot: p.Slot, Heading: p.Heading, Label: p.Label, Title: p.Title, Body: p.Body, ImageUrl: p.ImageUrl,
		Image2Url: p.Image2Url, ImageAlt: p.ImageAlt, ButtonLabel: p.ButtonLabel, LinkUrl: p.LinkUrl,
		Button2Label: p.Button2Label, Link2Url: p.Link2Url, ProductID: p.ProductID, SortOrder: p.SortOrder, IsActive: p.IsActive,
	})
	if err != nil {
		return gen.ListBannersRow{}, productError(err)
	}
	if n == 0 {
		return gen.ListBannersRow{}, ErrNotFound
	}
	return Get(ctx, q, id)
}

func Delete(ctx context.Context, q *gen.Queries, id int64) error {
	n, err := q.DeleteBanner(ctx, id)
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}
