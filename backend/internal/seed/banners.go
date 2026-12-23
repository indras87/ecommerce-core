package seed

import (
	"context"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/banner"
	"ecommerce-core/backend/internal/db/gen"
)

// banners mengisi banner awal store. Produk ditautkan lewat slug karena id berbeda di tiap database.
func banners(ctx context.Context, tx pgx.Tx) error {
	rows := []struct {
		banner.Input
		product string
	}{
		{Input: banner.Input{Slot: "announcement", Title: "Pakai kode HEMAT10 untuk potongan 10%"}},
		{Input: banner.Input{Slot: "info", Title: "Potongan ongkir Rp 20.000", Body: "Pakai kode ONGKIRGRATIS saat checkout."}},
		{Input: banner.Input{Slot: "info", Title: "Retur sampai 7 hari", Body: "Ajukan dari akun setelah barang diterima."}},
		{Input: banner.Input{
			Slot: "hero", Title: "Enak dipakai tiap hari.", Body: "Kaos, celana, sepatu, dan topi untuk dipakai berulang.",
			ImageURL: photoURL("1661181475147-bbd20ef65781", 960, 1290), Image2URL: photoURL("1715559522419-db7face19c1c", 960, 1240),
			ButtonLabel: "Belanja kaos", LinkURL: "/products?category=kaos",
			Button2Label: "Belanja celana", Link2URL: "/products?category=celana",
		}},
		{Input: banner.Input{Slot: "voucher", Label: "HEMAT10", Title: "Potongan 10%", Body: "maksimal Rp 50.000"}},
		{Input: banner.Input{Slot: "voucher", Label: "POTONG25K", Title: "Potongan Rp 25.000", Body: "belanja minimal Rp 100.000"}},
		{Input: banner.Input{Slot: "voucher", Label: "ONGKIRGRATIS", Title: "Potongan ongkir", Body: "hingga Rp 20.000"}},
		{Input: banner.Input{
			Slot: "highlight", Heading: "Wajib punya", Title: "Kaos Grafis", Body: "Sablon tahan cuci",
			ImageURL: photoURL("1627225793904-a2f900a6e4cf", 1000, 1330), ImageAlt: "Kaos putih dengan sablon di punggung", ButtonLabel: "Lihat kaos",
		}, product: "kaos-grafis"},
		{Input: banner.Input{
			Slot: "discount", Label: "Potongan", Title: "10%", Body: "maksimal Rp 50.000",
			ImageURL: photoURL("1524275406383-49f669cf763a", 1200, 1160), ButtonLabel: "Pakai HEMAT10", LinkURL: "/products",
		}},
		{Input: banner.Input{
			Slot: "weekend", Heading: "Untuk akhir pekan", Label: "SANTAI", Title: "Celana Jogger", Body: "Fleece untuk santai",
			ImageURL: photoURL("1789110520164-2389992e5d0f", 700, 933), Image2URL: photoURL("1776186432015-9258ba5ea4c7", 1000, 1150), ButtonLabel: "Lihat jogger",
		}, product: "celana-jogger"},
		{Input: banner.Input{
			Slot: "arrival", Heading: "Produk terbaru", Title: "Baru masuk", Body: "Kaos, celana, sepatu, dan topi.",
			ImageURL: photoURL("1622383129198-dacbb32854b5", 900, 1190), Image2URL: photoURL("1796922332378-a8015567742b", 900, 1200), ButtonLabel: "Lihat semua", LinkURL: "/products",
		}},
		{Input: banner.Input{
			Slot: "complement", Heading: "Pelengkap setelan", Label: "Ringan dan harian", Title: "Sneakers", ImageURL: photoURL("1625860191460-10a66c7384fb", 1000, 775),
		}, product: "sepatu-sneakers"},
		{Input: banner.Input{
			Slot: "complement", Label: "Strap bisa diatur", Title: "Topi Baseball", ImageURL: photoURL("1588850561407-ed78c282e89b", 1000, 775),
		}, product: "topi-baseball"},
		{Input: banner.Input{
			Slot: "gallery", Heading: "Ide setelan", ImageURL: photoURL("1622445270936-5dcb604970e7", 760, 1040), ImageAlt: "Kaos putih dengan jins dan tas kulit",
		}, product: "kaos-polos"},
		{Input: banner.Input{Slot: "gallery", ImageURL: photoURL("1618677603544-51162346e165", 760, 1040), ImageAlt: "Kaos putih, topi anyaman, dan sepatu kanvas"}, product: "sepatu-sneakers"},
		{Input: banner.Input{Slot: "gallery", ImageURL: photoURL("1553859943-a02c5418b798", 760, 1040), ImageAlt: "Kaos hijau muda dengan celana jogger hitam"}, product: "celana-jogger"},
		{Input: banner.Input{Slot: "gallery", ImageURL: photoURL("1513902501146-e2c7436cfe65", 760, 1040), ImageAlt: "Kaos putih bergambar dengan topi merah"}, product: "kaos-grafis"},
		{Input: banner.Input{Slot: "gallery", ImageURL: photoURL("1795436752704-a2ba0d53d91d", 760, 1040), ImageAlt: "Kaos krem dengan celana cokelat dan sepatu kanvas"}, product: "celana-chino"},
	}
	q := gen.New(tx)
	for i, r := range rows {
		in := r.Input
		in.SortOrder = i + 1
		if r.product != "" {
			var id int64
			err := tx.QueryRow(ctx, `SELECT id FROM products WHERE slug = $1`, r.product).Scan(&id)
			if err == pgx.ErrNoRows {
				in.LinkURL = "/products" // produk contoh sudah dihapus admin
			} else if err != nil {
				return err
			} else {
				in.ProductID = &id
			}
		}
		if _, err := banner.Create(ctx, q, in); err != nil {
			return err
		}
	}
	return nil
}
