// Package seed mengisi data contoh: katalog, voucher, dan banner. Dipakai cmd/seed dan cmd/api (SEED_ON_START).
package seed

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db"
)

// Run menjalankan tiap paket seed satu kali per database. Paket dicatat di seed_runs, jadi data contoh
// yang dihapus admin tidak dibuat ulang saat aplikasi dimulai lagi.
func Run(ctx context.Context, pool *pgxpool.Pool) error {
	for _, p := range []struct {
		name string
		fn   func(context.Context, pgx.Tx) error
	}{{"catalog-v1", catalog}, {"banners-v1", banners}, {"catalog-v2", catalogMore}} {
		err := db.WithTx(ctx, pool, func(tx pgx.Tx) error {
			// Dua proses yang mulai bersamaan: yang kedua menunggu di sini lalu melewati paket ini.
			tag, err := tx.Exec(ctx, `INSERT INTO seed_runs(name) VALUES ($1) ON CONFLICT DO NOTHING`, p.name)
			if err != nil || tag.RowsAffected() == 0 {
				return err
			}
			return p.fn(ctx, tx)
		})
		if err != nil {
			return fmt.Errorf("seed %s: %w", p.name, err)
		}
	}
	return nil
}

func fillPhotos(ctx context.Context, tx pgx.Tx, slug string, images map[string]string) error {
	for color, u := range images {
		if _, err := tx.Exec(ctx, `
			UPDATE products SET images = images || jsonb_build_object($2::text, $3::text), updated_at = now()
			WHERE slug = $1 AND (COALESCE(images->>$2, '') = '' OR images->>$2 LIKE 'https://placehold.co/%')`, slug, color, u); err != nil {
			return err
		}
	}
	return nil
}

func catalog(ctx context.Context, tx pgx.Tx) error {
	cats := map[string]string{"kaos": "Kaos", "celana": "Celana", "sepatu": "Sepatu", "aksesoris": "Aksesoris"}
	for slug, name := range cats {
		if _, err := tx.Exec(ctx, `INSERT INTO categories(name, slug) VALUES ($1,$2) ON CONFLICT (slug) DO NOTHING`, name, slug); err != nil {
			return err
		}
	}
	if err := insertProducts(ctx, tx, products()); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
			INSERT INTO vouchers(code, type, value, max_discount, min_subtotal, starts_at, ends_at) VALUES
			('HEMAT10','percentage',10,50000,0,now()-interval '1 day',now()+interval '1 year'),
			('POTONG25K','fixed',25000,NULL,100000,now()-interval '1 day',now()+interval '1 year'),
			('ONGKIRGRATIS','free_shipping',0,20000,0,now()-interval '1 day',now()+interval '1 year')
			ON CONFLICT (code) DO NOTHING`)
	return err
}

// catalogMore menambah produk sampai 5 per kategori dan mengisi galeri yang masih kosong. Paket sendiri,
// supaya database yang sudah menjalankan catalog-v1 juga mendapatkannya.
func catalogMore(ctx context.Context, tx pgx.Tx) error {
	if err := insertProducts(ctx, tx, moreProducts()); err != nil {
		return err
	}
	for slug := range galleries {
		if _, err := tx.Exec(ctx, `UPDATE products SET photos = $2, updated_at = now() WHERE slug = $1 AND photos = '[]'`, slug, galleryPhotos(slug)); err != nil {
			return err
		}
	}
	return nil
}

func insertProducts(ctx context.Context, tx pgx.Tx, list []product) error {
	for _, p := range list {
		images := map[string]string{}
		for _, v := range p.variants {
			images[v.color] = productPhoto(p.slug, v.color)
		}
		imgJSON, _ := json.Marshal(images)
		var pid int64
		err := tx.QueryRow(ctx, `
				INSERT INTO products(name, slug, short_description, description, category_id, weight_grams, images)
				SELECT $1,$2,$3,$4,id,$6,$7 FROM categories WHERE slug=$5
				ON CONFLICT (slug) DO NOTHING RETURNING id`,
			p.name, p.slug, p.short, p.desc, p.category, p.weight, imgJSON).Scan(&pid)
		if err == pgx.ErrNoRows {
			// Kategorinya sudah dihapus admin (tidak ada yang diisi), atau produk sudah ada: isi hanya foto yang kosong atau masih gambar sementara, foto dari admin tetap.
			if err := fillPhotos(ctx, tx, p.slug, images); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		for _, v := range p.variants {
			sku := fmt.Sprintf("%s-%s-%s", p.slug, v.size, v.color)
			var vid int64
			err := tx.QueryRow(ctx, `
					INSERT INTO product_variants(product_id, sku, size, color, price, stock)
					VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT (sku) DO NOTHING RETURNING id`,
				pid, sku, v.size, v.color, v.price, v.stock).Scan(&vid)
			if err == pgx.ErrNoRows {
				continue
			}
			if err != nil {
				return err
			}
			if v.stock > 0 {
				if _, err := tx.Exec(ctx, `
						INSERT INTO inventory_movements(variant_id, delta, stock_after, reason, note)
						VALUES ($1,$2,$2,'initial','seed')`, vid, v.stock); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
