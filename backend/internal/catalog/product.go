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
	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/inventory"
)

var (
	ErrSKUTaken      = errors.New("catalog: sku taken")
	ErrVariantExists = errors.New("catalog: variant exists")
	ErrImageRequired = errors.New("catalog: image required")
)

const (
	maxVariants = 100
	maxPhotos   = 10
)

var skuRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ProductInput berisi field produk yang diisi admin. Tag JSON dipakai langsung oleh handler.
type ProductInput struct {
	Name             string            `json:"name"`
	ShortDescription string            `json:"shortDescription"`
	Description      string            `json:"description"`
	CategorySlug     string            `json:"categorySlug"`
	WeightGrams      int               `json:"weightGrams"`
	Images           map[string]string `json:"images"`
	// Photos adalah galeri tambahan. Tidak dikirim (nil) saat mengubah produk berarti galeri lama dipertahankan.
	Photos []string `json:"photos"`
	// Sale: lihat parseSale.
	Sale json.RawMessage `json:"sale"`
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
	if len(in.Photos) > maxPhotos {
		return &ValidationError{"photos", fmt.Sprintf("maksimal %d foto", maxPhotos)}
	}
	for i, u := range in.Photos {
		if !strings.HasPrefix(u, "https://") || len(u) > 2048 {
			return &ValidationError{"photos", "URL foto harus diawali https://"}
		}
		if slices.Contains(in.Photos[:i], u) {
			return &ValidationError{"photos", "ada foto yang sama"}
		}
	}
	return nil
}

func (v VariantInput) Validate() error {
	if err := validSKU(v.SKU); err != nil {
		return err
	}
	if !slices.Contains(Sizes, v.Size) {
		return &ValidationError{"size", "ukuran tidak dikenal"}
	}
	if !slices.Contains(Colors, v.Color) {
		return &ValidationError{"color", "warna tidak dikenal"}
	}
	if err := validPrice(v.Price); err != nil {
		return err
	}
	if v.Stock < 0 || v.Stock > 100000 {
		return &ValidationError{"stock", "harus 0 sampai 100000"}
	}
	return nil
}

func validSKU(sku string) error {
	if n := len(sku); n < 1 || n > 64 || !skuRe.MatchString(sku) {
		return &ValidationError{"sku", "harus 1 sampai 64 karakter huruf, angka, titik, garis bawah atau strip"}
	}
	return nil
}

func validPrice(price int64) error {
	if price < 1 || price > 100000000 {
		return &ValidationError{"price", "harus 1 sampai 100000000"}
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
	SizeGuide    string
	Sale         *Sale
	// BasePrices terisi hanya pada detail publik saat promo berlaku: harga sebelum promo per id varian.
	BasePrices map[int64]int64
	Variants   []gen.ProductVariant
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
	photos, err := json.Marshal(append([]string{}, in.Photos...)) // nil menjadi [], bukan null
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
		// Serialkan pembuatan produk: dua nama sama bersamaan tidak boleh memilih slug yang sama.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('products.slug'))`); err != nil {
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
			Photos:           photos,
		})
		if err != nil {
			return err
		}
		if err := saveSale(ctx, q, p.ID, in.Sale); err != nil {
			return err
		}
		d = ProductDetail{Product: p, CategorySlug: cat.Slug}
		for _, v := range variants {
			row, err := insertVariant(ctx, q, p.ID, v)
			if err != nil {
				return err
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

// insertVariant menyimpan varian dan mencatat stok awal > 0 sebagai movement initial.
// Stok sudah ikut di INSERT, jadi tidak lewat inventory.Apply.
func insertVariant(ctx context.Context, q *gen.Queries, productID int64, v VariantInput) (gen.ProductVariant, error) {
	row, err := q.InsertVariant(ctx, gen.InsertVariantParams{
		ProductID: productID, Sku: v.SKU, Size: v.Size, Color: v.Color, Price: v.Price, Stock: int32(v.Stock),
	})
	switch {
	case uniqueViolation(err, "product_variants_sku_key"):
		return row, ErrSKUTaken
	case uniqueViolation(err, "product_variants_product_id_size_color_key"):
		return row, ErrVariantExists
	case err != nil:
		return row, err
	}
	if row.Stock > 0 {
		err = q.InsertMovement(ctx, gen.InsertMovementParams{
			VariantID: row.ID, Delta: row.Stock, Reason: inventory.ReasonInitial, StockAfter: row.Stock,
		})
	}
	return row, err
}

// UpdateProduct mengganti field produk (bukan varian). Setiap warna varian yang ada harus tetap punya gambar.
func (s *Service) UpdateProduct(ctx context.Context, id int64, in ProductInput) (ProductDetail, error) {
	if err := in.Validate(); err != nil {
		return ProductDetail{}, err
	}
	if _, _, err := parseSale(in.Sale); err != nil {
		return ProductDetail{}, err
	}
	images, err := json.Marshal(in.Images)
	if err != nil {
		return ProductDetail{}, err
	}
	var photos []byte // nil: galeri lama dipertahankan
	if in.Photos != nil {
		if photos, err = json.Marshal(in.Photos); err != nil {
			return ProductDetail{}, err
		}
	}
	var d ProductDetail
	err = db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		if _, err := q.LockProduct(ctx, id); errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		cat, err := q.GetCategoryBySlug(ctx, in.CategorySlug)
		if errors.Is(err, pgx.ErrNoRows) {
			return &ValidationError{"categorySlug", "kategori tidak ditemukan"}
		}
		if err != nil {
			return err
		}
		vs, err := q.ListVariantsByProduct(ctx, id)
		if err != nil {
			return err
		}
		for _, v := range vs {
			if err := requireImage(v.Color, in.Images); err != nil {
				return err
			}
		}
		p, err := q.UpdateProduct(ctx, gen.UpdateProductParams{
			ID:               id,
			Name:             strings.TrimSpace(in.Name),
			ShortDescription: strings.TrimSpace(in.ShortDescription),
			Description:      strings.TrimSpace(in.Description),
			CategoryID:       cat.ID,
			WeightGrams:      int32(in.WeightGrams),
			Images:           images,
			Photos:           photos,
		})
		if err != nil {
			return err
		}
		if err := saveSale(ctx, q, p.ID, in.Sale); err != nil {
			return err
		}
		d = ProductDetail{Product: p, CategorySlug: cat.Slug, Variants: vs}
		return nil
	})
	if err != nil {
		return ProductDetail{}, err
	}
	return d, nil
}

// DeleteProduct menghapus produk beserta varian. Varian yang pernah dipesan tetap aman di order_items.
func (s *Service) DeleteProduct(ctx context.Context, id int64) error {
	n, err := s.q.DeleteProduct(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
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
		CategoryID: r.CategoryID, WeightGrams: r.WeightGrams, Images: r.Images, Photos: r.Photos, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	return ProductDetail{Product: p, CategorySlug: r.CategorySlug, SizeGuide: r.SizeGuide,
		Sale: saleOf(r.SalePercent, r.SaleStartsAt, r.SaleEndsAt), Variants: vs}, nil
}

// PublicFilter adalah filter daftar produk publik. Sort: newest, oldest, price_asc, price_desc (kosong = newest).
type PublicFilter struct {
	Search, Category, Sort string
	// SavedBy membatasi ke wishlist pengguna ini, terbaru disimpan dulu.
	SavedBy       string
	SaleOnly      bool
	Limit, Offset int
}

// ListPublicProducts mengembalikan produk yang punya minimal satu varian. Produk tanpa varian tidak tampil.
func (s *Service) ListPublicProducts(ctx context.Context, f PublicFilter) ([]gen.ListPublicProductsRow, int64, error) {
	search := EscapeLike(strings.TrimSpace(f.Search))
	at := pgtype.Timestamptz{Time: s.Clock(), Valid: true}
	rows, err := s.q.ListPublicProducts(ctx, gen.ListPublicProductsParams{
		Search: search, Category: f.Category, Sort: f.Sort, Lim: int32(f.Limit), Off: int32(f.Offset), SavedBy: f.SavedBy, SaleOnly: f.SaleOnly, At: at,
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := s.q.CountPublicProducts(ctx, gen.CountPublicProductsParams{Search: search, Category: f.Category, SavedBy: f.SavedBy, SaleOnly: f.SaleOnly, At: at})
	return rows, total, err
}

// GetPublicProduct mengembalikan detail produk yang punya varian; produk tanpa varian dianggap tidak ada.
func (s *Service) GetPublicProduct(ctx context.Context, id int64) (ProductDetail, error) {
	d, err := s.GetProductAdmin(ctx, id)
	if err != nil {
		return ProductDetail{}, err
	}
	if len(d.Variants) == 0 {
		return ProductDetail{}, ErrNotFound
	}
	at := s.Clock()
	if !d.Sale.Active(at) {
		d.Sale = nil // promo yang belum mulai tidak dibocorkan ke publik
		return d, nil
	}
	rows, err := s.q.ListPublicVariants(ctx, gen.ListPublicVariantsParams{At: pgtype.Timestamptz{Time: at, Valid: true}, ProductID: id})
	if err != nil {
		return ProductDetail{}, err
	}
	prices := make(map[int64]int64, len(rows))
	d.BasePrices = make(map[int64]int64, len(rows))
	for _, r := range rows {
		prices[r.ID], d.BasePrices[r.ID] = r.Price, r.BasePrice
	}
	for i := range d.Variants {
		d.Variants[i].Price = prices[d.Variants[i].ID]
	}
	return d, nil
}

// VariantsByIDs mengembalikan varian beserta nama produk dan gambar. Id yang tidak ada tidak dikembalikan.
func (s *Service) VariantsByIDs(ctx context.Context, ids []int64) ([]gen.GetVariantsByIDsRow, error) {
	return s.q.GetVariantsByIDs(ctx, gen.GetVariantsByIDsParams{At: pgtype.Timestamptz{Time: s.Clock(), Valid: true}, Ids: ids})
}
