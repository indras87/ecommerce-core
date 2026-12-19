package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/inventory"
)

var (
	ErrSKUTaken      = errors.New("catalog: sku taken")
	ErrVariantExists = errors.New("catalog: variant exists")
	ErrImageRequired = errors.New("catalog: image required")
)

const maxVariants = 100

var skuRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ProductInput berisi field produk yang diisi admin. Tag JSON dipakai langsung oleh handler.
type ProductInput struct {
	Name             string            `json:"name"`
	ShortDescription string            `json:"shortDescription"`
	Description      string            `json:"description"`
	CategorySlug     string            `json:"categorySlug"`
	WeightGrams      int               `json:"weightGrams"`
	Images           map[string]string `json:"images"`
}

// VariantInput adalah satu kombinasi ukuran dan warna dengan harga dan stok awal.
type VariantInput struct {
	SKU   string `json:"sku"`
	Size  string `json:"size"`
	Color string `json:"color"`
	Price int64  `json:"price"`
	Stock int    `json:"stock"`
}

func runeLen(s string) int { return utf8.RuneCountInString(strings.TrimSpace(s)) }

func (in ProductInput) Validate() error {
	if n := runeLen(in.Name); n < 1 || n > 120 {
		return &ValidationError{"name", "harus 1 sampai 120 karakter"}
	}
	if n := runeLen(in.ShortDescription); n < 1 || n > 60 {
		return &ValidationError{"shortDescription", "harus 1 sampai 60 karakter"}
	}
	if n := runeLen(in.Description); n < 1 || n > 5000 {
		return &ValidationError{"description", "harus 1 sampai 5000 karakter"}
	}
	if strings.TrimSpace(in.CategorySlug) == "" {
		return &ValidationError{"categorySlug", "wajib diisi"}
	}
	if in.WeightGrams < 1 || in.WeightGrams > 100000 {
		return &ValidationError{"weightGrams", "harus 1 sampai 100000"}
	}
	for _, color := range slices.Sorted(maps.Keys(in.Images)) {
		if !slices.Contains(Colors, color) {
			return &ValidationError{"images", "warna " + color + " tidak dikenal"}
		}
		if u := in.Images[color]; !strings.HasPrefix(u, "https://") || len(u) > 2048 {
			return &ValidationError{"images", "URL gambar " + color + " harus diawali https://"}
		}
	}
	return nil
}

func (v VariantInput) Validate() error {
	if n := len(v.SKU); n < 1 || n > 64 || !skuRe.MatchString(v.SKU) {
		return &ValidationError{"sku", "harus 1 sampai 64 karakter huruf, angka, titik, garis bawah atau strip"}
	}
	if !slices.Contains(Sizes, v.Size) {
		return &ValidationError{"size", "ukuran tidak dikenal"}
	}
	if !slices.Contains(Colors, v.Color) {
		return &ValidationError{"color", "warna tidak dikenal"}
	}
	if v.Price < 1 || v.Price > 100000000 {
		return &ValidationError{"price", "harus 1 sampai 100000000"}
	}
	if v.Stock < 0 || v.Stock > 100000 {
		return &ValidationError{"stock", "harus 0 sampai 100000"}
	}
	return nil
}

// checkVariants memeriksa daftar varian dan memastikan setiap warna yang dipakai punya gambar.
func checkVariants(vs []VariantInput, images map[string]string) error {
	if len(vs) < 1 || len(vs) > maxVariants {
		return &ValidationError{"variants", "harus 1 sampai 100 varian"}
	}
	seen := map[string]bool{}
	for _, v := range vs {
		if err := v.Validate(); err != nil {
			return err
		}
		key := v.Size + "/" + v.Color
		if seen[key] {
			return &ValidationError{"variants", "kombinasi ukuran dan warna ganda"}
		}
		seen[key] = true
	}
	for _, v := range vs {
		if err := requireImage(v.Color, images); err != nil {
			return err
		}
	}
	return nil
}

// requireImage mengembalikan ErrImageRequired jika warna belum punya gambar.
func requireImage(color string, images map[string]string) error {
	if images[color] == "" {
		return fmt.Errorf("%w: %s", ErrImageRequired, color)
	}
	return nil
}

// Slugify membuat slug dari nama: huruf kecil a-z dan angka, dipisah satu strip.
func Slugify(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		isAlnum := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		switch {
		case isAlnum:
			b.WriteRune(r)
		case b.Len() > 0 && b.String()[b.Len()-1] != '-':
			b.WriteByte('-')
		}
	}
	s := strings.TrimSuffix(b.String(), "-")
	if s == "" {
		return "produk"
	}
	return s
}

// EscapeLike membuat teks pencarian aman untuk ILIKE: %, _ dan \ dianggap huruf biasa.
func EscapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func uniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == constraint
}

// ProductDetail adalah produk beserta seluruh varian.
type ProductDetail struct {
	Product      gen.Product
	CategorySlug string
	Variants     []gen.ProductVariant
}

// ProductFilter adalah filter daftar produk admin.
type ProductFilter struct {
	Search, Category string
	Limit, Offset    int
}

// CreateProduct menyimpan produk dan varian dalam satu transaksi. Stok awal > 0 dicatat sebagai movement initial.
func (s *Service) CreateProduct(ctx context.Context, in ProductInput, variants []VariantInput) (ProductDetail, error) {
	if err := in.Validate(); err != nil {
		return ProductDetail{}, err
	}
	if err := checkVariants(variants, in.Images); err != nil {
		return ProductDetail{}, err
	}
	images, err := json.Marshal(in.Images)
	if err != nil {
		return ProductDetail{}, err
	}
	var d ProductDetail
	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		cat, err := q.GetCategoryBySlug(ctx, in.CategorySlug)
		if errors.Is(err, pgx.ErrNoRows) {
			return &ValidationError{"categorySlug", "kategori tidak ditemukan"}
		}
		if err != nil {
			return err
		}
		slug, err := freeSlug(ctx, q, Slugify(in.Name))
		if err != nil {
			return err
		}
		p, err := q.InsertProduct(ctx, gen.InsertProductParams{
			Name:             strings.TrimSpace(in.Name),
			Slug:             slug,
			ShortDescription: strings.TrimSpace(in.ShortDescription),
			Description:      strings.TrimSpace(in.Description),
			CategoryID:       cat.ID,
			WeightGrams:      int32(in.WeightGrams),
			Images:           images,
		})
		if err != nil {
			return err
		}
		d = ProductDetail{Product: p, CategorySlug: cat.Slug}
		for _, v := range variants {
			row, err := q.InsertVariant(ctx, gen.InsertVariantParams{
				ProductID: p.ID, Sku: v.SKU, Size: v.Size, Color: v.Color, Price: v.Price, Stock: int32(v.Stock),
			})
			switch {
			case uniqueViolation(err, "product_variants_sku_key"):
				return ErrSKUTaken
			case uniqueViolation(err, "product_variants_product_id_size_color_key"):
				return ErrVariantExists
			case err != nil:
				return err
			}
			if row.Stock > 0 {
				if err := insertInitialMovement(ctx, q, row.ID, row.Stock); err != nil {
					return err
				}
			}
			d.Variants = append(d.Variants, row)
		}
		return nil
	})
	if err != nil {
		return ProductDetail{}, err
	}
	return d, nil
}

// insertInitialMovement mencatat stok awal. Stok sudah ikut di INSERT varian, jadi tidak lewat inventory.Apply.
func insertInitialMovement(ctx context.Context, q *gen.Queries, variantID int64, stock int32) error {
	return q.InsertMovement(ctx, gen.InsertMovementParams{
		VariantID:  variantID,
		Delta:      stock,
		Reason:     inventory.ReasonInitial,
		StockAfter: stock,
	})
}

// freeSlug mengembalikan base jika belum dipakai, lalu base-2, base-3, dan seterusnya.
func freeSlug(ctx context.Context, q *gen.Queries, base string) (string, error) {
	slug := base
	for n := 2; ; n++ {
		taken, err := q.ProductSlugExists(ctx, slug)
		if err != nil {
			return "", err
		}
		if !taken {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, n)
	}
}

// ListAdminProducts mengembalikan daftar produk (termasuk yang tanpa varian) dan total hasil filter.
func (s *Service) ListAdminProducts(ctx context.Context, f ProductFilter) ([]gen.ListAdminProductsRow, int64, error) {
	search := EscapeLike(strings.TrimSpace(f.Search))
	rows, err := s.q.ListAdminProducts(ctx, gen.ListAdminProductsParams{
		Search: search, Category: f.Category, Lim: int32(f.Limit), Off: int32(f.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := s.q.CountAdminProducts(ctx, gen.CountAdminProductsParams{Search: search, Category: f.Category})
	return rows, total, err
}

// GetProductAdmin mengembalikan detail produk; ErrNotFound jika id tidak ada.
func (s *Service) GetProductAdmin(ctx context.Context, id int64) (ProductDetail, error) {
	r, err := s.q.GetProduct(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProductDetail{}, ErrNotFound
	}
	if err != nil {
		return ProductDetail{}, err
	}
	vs, err := s.q.ListVariantsByProduct(ctx, id)
	if err != nil {
		return ProductDetail{}, err
	}
	p := gen.Product{
		ID: r.ID, Name: r.Name, Slug: r.Slug, ShortDescription: r.ShortDescription, Description: r.Description,
		CategoryID: r.CategoryID, WeightGrams: r.WeightGrams, Images: r.Images, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	return ProductDetail{Product: p, CategorySlug: r.CategorySlug, Variants: vs}, nil
}
