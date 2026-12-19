// Command seed mengisi data contoh. Aman dijalankan berulang.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db"
)

type variant struct {
	size, color string
	price       int64
	stock       int
}

type product struct {
	name, slug, short, desc, category string
	weight                            int
	variants                          []variant
}

func img(name string) string { return "https://placehold.co/600x600?text=" + url.QueryEscape(name) }

func products() []product {
	return []product{
		{"Kaos Polos", "kaos-polos", "Kaos katun nyaman", "Kaos polos berbahan katun combed 30s.", "kaos", 200, []variant{
			{"m", "black", 99000, 25}, {"l", "black", 99000, 0}, {"xl", "black", 119000, 15},
			{"m", "white", 99000, 1}, {"l", "white", 99000, 30}, {"xl", "white", 119000, 12},
		}},
		{"Kaos Grafis", "kaos-grafis", "Kaos sablon grafis", "Kaos dengan sablon grafis tahan cuci.", "kaos", 220, []variant{
			{"m", "red", 129000, 20}, {"l", "red", 129000, 18}, {"m", "blue", 129000, 22},
		}},
		{"Celana Chino", "celana-chino", "Celana chino slim fit", "Celana chino bahan twill stretch.", "celana", 600, []variant{
			{"34", "brown", 249000, 14}, {"36", "brown", 249000, 16}, {"34", "black", 249000, 20},
		}},
		{"Celana Jogger", "celana-jogger", "Jogger santai", "Celana jogger fleece untuk santai.", "celana", 500, []variant{
			{"m", "gray", 179000, 30}, {"l", "gray", 179000, 25}, {"l", "black", 179000, 40},
		}},
		{"Sepatu Sneakers", "sepatu-sneakers", "Sneakers harian", "Sneakers ringan dengan sol karet.", "sepatu", 1200, []variant{
			{"40", "white", 399000, 12}, {"41", "white", 399000, 10}, {"42", "black", 399000, 15},
		}},
		{"Topi Baseball", "topi-baseball", "Topi baseball katun", "Topi baseball dengan strap adjustable.", "aksesoris", 100, []variant{
			{"m", "black", 59000, 50}, {"m", "blue", 59000, 35},
		}},
	}
}

func seed(ctx context.Context, pool *pgxpool.Pool) error {
	return db.WithTx(ctx, pool, func(tx pgx.Tx) error {
		cats := map[string]string{"kaos": "Kaos", "celana": "Celana", "sepatu": "Sepatu", "aksesoris": "Aksesoris"}
		for slug, name := range cats {
			if _, err := tx.Exec(ctx, `INSERT INTO categories(name, slug) VALUES ($1,$2) ON CONFLICT (slug) DO NOTHING`, name, slug); err != nil {
				return err
			}
		}
		for _, p := range products() {
			images := map[string]string{}
			for _, v := range p.variants {
				images[v.color] = img(p.name + " " + v.color)
			}
			imgJSON, _ := json.Marshal(images)
			var pid int64
			err := tx.QueryRow(ctx, `
				INSERT INTO products(name, slug, short_description, description, category_id, weight_grams, images)
				VALUES ($1,$2,$3,$4,(SELECT id FROM categories WHERE slug=$5),$6,$7)
				ON CONFLICT (slug) DO NOTHING RETURNING id`,
				p.name, p.slug, p.short, p.desc, p.category, p.weight, imgJSON).Scan(&pid)
			if err == pgx.ErrNoRows {
				continue // produk sudah ada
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
		_, err := tx.Exec(ctx, `
			INSERT INTO vouchers(code, type, value, max_discount, min_subtotal, starts_at, ends_at) VALUES
			('HEMAT10','percentage',10,50000,0,now()-interval '1 day',now()+interval '1 year'),
			('POTONG25K','fixed',25000,NULL,100000,now()-interval '1 day',now()+interval '1 year'),
			('ONGKIRGRATIS','free_shipping',0,20000,0,now()-interval '1 day',now()+interval '1 year')
			ON CONFLICT (code) DO NOTHING`)
		return err
	})
}

func main() {
	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		slog.Error("DATABASE_URL belum diisi")
		os.Exit(1)
	}
	if err := db.Migrate(ctx, dsn); err != nil {
		slog.Error("migrasi gagal", "error", err)
		os.Exit(1)
	}
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		slog.Error("koneksi database gagal", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := seed(ctx, pool); err != nil {
		slog.Error("seed gagal", "error", err)
		os.Exit(1)
	}
	slog.Info("seed selesai")
}
