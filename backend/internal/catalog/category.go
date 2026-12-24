// Package catalog berisi aturan dan service katalog (kategori, produk).
package catalog

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db/gen"
)

var (
	ErrNotFound      = errors.New("catalog: not found")
	ErrSlugTaken     = errors.New("catalog: slug taken")
	ErrCategoryInUse = errors.New("catalog: category in use")
)

// ValidationError menyebut field yang salah; handler mengubahnya menjadi 400 validation_error.
type ValidationError struct{ Field, Message string }

func (e *ValidationError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

var slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type CategoryInput struct {
	Name, Slug string
	// SizeGuide nil saat mengubah berarti panduan lama dipertahankan.
	SizeGuide *string
}

func (in CategoryInput) Validate() error {
	if n := utf8.RuneCountInString(strings.TrimSpace(in.Name)); n < 1 || n > 100 {
		return &ValidationError{"name", "harus 1 sampai 100 karakter"}
	}
	if n := utf8.RuneCountInString(in.Slug); n < 1 || n > 100 || !slugRe.MatchString(in.Slug) {
		return &ValidationError{"slug", "format tidak valid"}
	}
	if in.SizeGuide != nil {
		return validateSizeGuide(*in.SizeGuide)
	}
	return nil
}

type Service struct {
	pool *pgxpool.Pool
	q    *gen.Queries
	// Clock menentukan promo mana yang sedang berlaku.
	Clock func() time.Time
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, q: gen.New(pool), Clock: time.Now}
}

func pgCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func (s *Service) ListCategories(ctx context.Context) ([]gen.Category, error) {
	return s.q.ListCategories(ctx)
}

func (s *Service) CreateCategory(ctx context.Context, in CategoryInput) (gen.Category, error) {
	if err := in.Validate(); err != nil {
		return gen.Category{}, err
	}
	c, err := s.q.CreateCategory(ctx, gen.CreateCategoryParams{Name: strings.TrimSpace(in.Name), Slug: in.Slug, SizeGuide: deref(in.SizeGuide)})
	if pgCode(err) == "23505" {
		return gen.Category{}, ErrSlugTaken
	}
	return c, err
}

func (s *Service) UpdateCategory(ctx context.Context, id int64, in CategoryInput) (gen.Category, error) {
	if err := in.Validate(); err != nil {
		return gen.Category{}, err
	}
	c, err := s.q.UpdateCategory(ctx, gen.UpdateCategoryParams{ID: id, Name: strings.TrimSpace(in.Name), Slug: in.Slug, SizeGuide: sizeGuideParam(in.SizeGuide)})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return gen.Category{}, ErrNotFound
	case pgCode(err) == "23505":
		return gen.Category{}, ErrSlugTaken
	}
	return c, err
}

func (s *Service) DeleteCategory(ctx context.Context, id int64) error {
	n, err := s.q.DeleteCategory(ctx, id)
	if pgCode(err) == "23503" {
		return ErrCategoryInUse
	}
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
