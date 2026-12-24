// Package review berisi ulasan produk: ditulis pembeli untuk barang yang sudah diterima, tampil di halaman
// produk, dibalas atau disembunyikan admin.
package review

import (
	"context"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/order"
)

var (
	ErrOrderNotFound   = errors.New("review: order tidak ditemukan")
	ErrNotDelivered    = errors.New("review: order belum diterima")
	ErrProductGone     = errors.New("review: produk sudah tidak dijual")
	ErrInvalidPhotoURL = errors.New("review: URL foto tidak valid")
	ErrNotFound        = errors.New("review: ulasan tidak ditemukan")
)

const (
	maxBody       = 1000
	maxPhotos     = 3
	summaryPhotos = 5
)

var (
	publicFilters = []string{"", "photos", "high", "low"}
	adminFilters  = []string{"", "unreplied", "low", "hidden"}
)

// ValidFilter dan ValidAdminFilter melaporkan apakah saringan daftar dikenal.
func ValidFilter(f string) bool      { return slices.Contains(publicFilters, f) }
func ValidAdminFilter(f string) bool { return slices.Contains(adminFilters, f) }

type Service struct {
	Pool            *pgxpool.Pool
	CloudinaryCloud string
}

type Item struct {
	OrderItemID int64    `json:"orderItemId"`
	Rating      int      `json:"rating"`
	Body        string   `json:"body"`
	PhotoURLs   []string `json:"photoUrls"`
}

func invalid(field, msg string) error {
	return &order.InputError{Code: "validation_error", Message: field + ": " + msg}
}

func (s *Service) validate(items []Item) error {
	if n := len(items); n < 1 || n > 50 {
		return invalid("items", "harus 1 sampai 50 barang")
	}
	seen := make(map[int64]bool, len(items))
	for i := range items {
		it := &items[i]
		if seen[it.OrderItemID] {
			return invalid("items", "orderItemId tidak boleh ganda")
		}
		seen[it.OrderItemID] = true
		if it.Rating < 1 || it.Rating > 5 {
			return invalid("rating", "harus 1 sampai 5")
		}
		body, err := order.CleanText("body", it.Body, 0, maxBody)
		if err != nil {
			return err
		}
		it.Body = body
		if len(it.PhotoURLs) > maxPhotos {
			return invalid("photoUrls", "maksimal 3 foto")
		}
		for _, p := range it.PhotoURLs {
			if !order.ValidPhoto(s.CloudinaryCloud, p) {
				return ErrInvalidPhotoURL
			}
		}
		if it.PhotoURLs == nil {
			it.PhotoURLs = []string{}
		}
	}
	return nil
}

// Submit menyimpan atau mengubah ulasan untuk barang di order milik userID. Semua barang tersimpan atau tidak sama sekali.
func (s *Service) Submit(ctx context.Context, userID string, orderID int64, items []Item) error {
	if err := s.validate(items); err != nil {
		return err
	}
	return db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		o, err := q.GetOrderForUpdate(ctx, orderID)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && o.UserID != userID) {
			return ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		if order.Status(o.Status) != order.Delivered {
			return ErrNotDelivered
		}
		rows, err := q.ListOrderItemReviews(ctx, o.ID)
		if err != nil {
			return err
		}
		bought := make(map[int64]gen.ListOrderItemReviewsRow, len(rows))
		for _, r := range rows {
			bought[r.OrderItemID] = r
		}
		for _, it := range items {
			b, ok := bought[it.OrderItemID]
			if !ok {
				return invalid("items", "barang bukan milik order")
			}
			if b.ProductID == 0 && b.Rating == 0 {
				return ErrProductGone
			}
			if err := q.UpsertReview(ctx, gen.UpsertReviewParams{
				OrderItemID: it.OrderItemID, ProductID: b.ProductID, AuthorName: order.ReviewerName(o.CustomerName),
				Rating: int16(it.Rating), Body: it.Body, PhotoUrls: it.PhotoURLs,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// Summary adalah ringkasan ulasan satu produk. Stars[0] = jumlah bintang 1.
type Summary struct {
	Average    float64  `json:"average"` // satu angka di belakang koma; 0 bila belum ada ulasan
	Count      int64    `json:"count"`
	Stars      [5]int64 `json:"stars"`
	Photos     []string `json:"photos"` // foto terbaru
	PhotoCount int64    `json:"photoCount"`
}

func summarize(r gen.ProductReviewStatsRow) Summary {
	out := Summary{Stars: [5]int64{r.Stars1, r.Stars2, r.Stars3, r.Stars4, r.Stars5}, Photos: []string{}, PhotoCount: r.PhotoCount}
	var sum int64
	for i, n := range out.Stars {
		out.Count += n
		sum += n * int64(i+1)
	}
	if out.Count > 0 {
		out.Average = math.Round(float64(sum)*10/float64(out.Count)) / 10
	}
	return out
}

func (s *Service) Summary(ctx context.Context, productID int64) (Summary, error) {
	q := gen.New(s.Pool)
	st, err := q.ProductReviewStats(ctx, pid(productID))
	if err != nil {
		return Summary{}, err
	}
	out := summarize(st)
	if out.PhotoCount > 0 {
		if out.Photos, err = q.ProductReviewPhotos(ctx, gen.ProductReviewPhotosParams{ProductID: pid(productID), Lim: summaryPhotos}); err != nil {
			return Summary{}, err
		}
	}
	return out, nil
}

// Public adalah ulasan yang tampil di halaman produk.
type Public struct {
	ID        int64     `json:"id"`
	Author    string    `json:"author"`
	Rating    int16     `json:"rating"`
	Body      string    `json:"body"`
	PhotoURLs []string  `json:"photoUrls"`
	Size      string    `json:"size"`
	Color     string    `json:"color"`
	Reply     string    `json:"reply"`
	CreatedAt time.Time `json:"createdAt"`
}

// List mengembalikan ulasan yang tampil untuk satu produk, terbaru dulu. Produk tidak ada menghasilkan ErrNotFound.
func (s *Service) List(ctx context.Context, productID int64, filter string, limit, offset int) ([]Public, int64, error) {
	q := gen.New(s.Pool)
	ok, err := q.ProductExists(ctx, productID)
	if err != nil {
		return nil, 0, err
	}
	if !ok {
		return nil, 0, ErrNotFound
	}
	rows, err := q.ListProductReviews(ctx, gen.ListProductReviewsParams{ProductID: pid(productID), Filter: filter, Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.CountProductReviews(ctx, gen.CountProductReviewsParams{ProductID: pid(productID), Filter: filter})
	if err != nil {
		return nil, 0, err
	}
	out := make([]Public, len(rows))
	for i, r := range rows {
		out[i] = Public{r.ID, r.AuthorName, r.Rating, r.Body, r.PhotoUrls, r.Size, r.Color, r.Reply, r.CreatedAt.Time.UTC()}
	}
	return out, total, nil
}

// AdminItem adalah satu baris daftar ulasan untuk admin.
type AdminItem struct {
	ID          int64     `json:"id"`
	Author      string    `json:"author"`
	Rating      int16     `json:"rating"`
	Body        string    `json:"body"`
	PhotoCount  int32     `json:"photoCount"`
	Replied     bool      `json:"replied"`
	Hidden      bool      `json:"hidden"`
	ProductName string    `json:"productName"`
	Size        string    `json:"size"`
	Color       string    `json:"color"`
	Image       string    `json:"image"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (s *Service) ListAdmin(ctx context.Context, filter string, limit, offset int) ([]AdminItem, int64, error) {
	q := gen.New(s.Pool)
	rows, err := q.ListReviewsAdmin(ctx, gen.ListReviewsAdminParams{Filter: filter, Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := q.CountReviewsAdmin(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	out := make([]AdminItem, len(rows))
	for i, r := range rows {
		out[i] = AdminItem{r.ID, r.AuthorName, r.Rating, r.Body, r.PhotoCount, r.Replied, r.Hidden, r.ProductName, r.Size, r.Color, r.ImageUrl, r.CreatedAt.Time.UTC()}
	}
	return out, total, nil
}

// AdminDetail adalah satu ulasan beserta pembeli, order, dan rata-rata produknya. Product nil: produknya sudah dihapus.
type AdminDetail struct {
	Public
	Hidden        bool     `json:"hidden"`
	EditedHidden  bool     `json:"editedWhileHidden"` // pembeli mengubahnya setelah disembunyikan
	OrderID       int64    `json:"orderId"`
	CustomerEmail string   `json:"customerEmail"`
	ProductName   string   `json:"productName"`
	Image         string   `json:"image"`
	Product       *Summary `json:"product"`
}

func (s *Service) AdminGet(ctx context.Context, id int64) (*AdminDetail, error) {
	r, err := gen.New(s.Pool).GetReviewAdmin(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p := r.ProductReview
	d := &AdminDetail{
		Public: Public{p.ID, p.AuthorName, p.Rating, p.Body, p.PhotoUrls, r.Size, r.Color, p.Reply, p.CreatedAt.Time.UTC()},
		Hidden: p.HiddenAt.Valid, EditedHidden: p.HiddenAt.Valid && p.UpdatedAt.Time.After(p.HiddenAt.Time),
		OrderID: r.OrderID, CustomerEmail: r.CustomerEmail, ProductName: r.ProductName, Image: r.ImageUrl,
	}
	if p.ProductID.Valid {
		sum, err := s.Summary(ctx, p.ProductID.Int64)
		if err != nil {
			return nil, err
		}
		d.Product = &sum
	}
	return d, nil
}

// Reply menyimpan balasan toko; teks kosong menghapusnya.
func (s *Service) Reply(ctx context.Context, id int64, text string) error {
	text, err := order.CleanText("reply", text, 0, maxBody)
	if err != nil {
		return err
	}
	return found(gen.New(s.Pool).SetReviewReply(ctx, gen.SetReviewReplyParams{ID: id, Reply: text}))
}

// SetHidden menyembunyikan ulasan dari halaman produk dan rata-ratanya, atau menampilkannya lagi.
func (s *Service) SetHidden(ctx context.Context, id int64, hidden bool) error {
	return found(gen.New(s.Pool).SetReviewHidden(ctx, gen.SetReviewHiddenParams{ID: id, Hidden: hidden}))
}

func pid(id int64) pgtype.Int8 { return pgtype.Int8{Int64: id, Valid: true} }

func found(n int64, err error) error {
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}
