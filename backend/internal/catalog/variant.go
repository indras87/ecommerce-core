package catalog

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
)

// VariantUpdate hanya mengubah SKU dan harga. Stok berubah lewat penyesuaian stok; ukuran dan warna tetap.
type VariantUpdate struct {
	SKU   string `json:"sku"`
	Price int64  `json:"price"`
}

func (u VariantUpdate) Validate() error {
	if err := validSKU(u.SKU); err != nil {
		return err
	}
	return validPrice(u.Price)
}

// AddVariant menambah varian ke produk. Warna varian harus sudah punya gambar di produk.
func (s *Service) AddVariant(ctx context.Context, productID int64, in VariantInput) (gen.ProductVariant, error) {
	if err := in.Validate(); err != nil {
		return gen.ProductVariant{}, err
	}
	var row gen.ProductVariant
	err := db.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		p, err := q.LockProduct(ctx, productID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var images map[string]string
		if err := json.Unmarshal(p.Images, &images); err != nil {
			return err
		}
		if err := requireImage(in.Color, images); err != nil {
			return err
		}
		row, err = insertVariant(ctx, q, productID, in)
		return err
	})
	if err != nil {
		return gen.ProductVariant{}, err
	}
	return row, nil
}

// UpdateVariant mengubah SKU dan harga varian. Harga order lama tidak ikut berubah (snapshot).
func (s *Service) UpdateVariant(ctx context.Context, id int64, in VariantUpdate) (gen.ProductVariant, error) {
	if err := in.Validate(); err != nil {
		return gen.ProductVariant{}, err
	}
	row, err := s.q.UpdateVariant(ctx, gen.UpdateVariantParams{ID: id, Sku: in.SKU, Price: in.Price})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return row, ErrNotFound
	case uniqueViolation(err, "product_variants_sku_key"):
		return row, ErrSKUTaken
	}
	return row, err
}

// DeleteVariant menghapus varian. order_items.variant_id menjadi NULL; snapshot tetap utuh.
func (s *Service) DeleteVariant(ctx context.Context, id int64) error {
	n, err := s.q.DeleteVariant(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
