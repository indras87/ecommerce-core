package seed

import (
	"fmt"
	"strings"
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

// photos berisi foto Unsplash per "slug/warna": ID foto dan potongan gambar bila perlu. Kredit: docs/KREDIT_FOTO.md.
var photos = map[string]string{
	"kaos-polos/white":      "1722310752951-4d459d28c678",
	"kaos-polos/black":      "1622383129198-dacbb32854b5",
	"kaos-grafis/red":       "1794151090062-b698fa0fa93f" + focus(.62, 1.5),
	"kaos-grafis/blue":      "1554413186-19ecba65e476" + focus(.75, 1.25),
	"celana-chino/brown":    "1796922332378-a8015567742b",
	"celana-chino/black":    "1584865288642-42078afe6942" + focus(.66, 1.35),
	"celana-jogger/gray":    "1789110520164-2389992e5d0f",
	"celana-jogger/black":   "1590759483822-b2fee5aa6bd3" + focus(.75, 1.7),
	"sepatu-sneakers/white": "1625860191460-10a66c7384fb",
	"sepatu-sneakers/black": "1653868248894-fd2882c61524",
	"topi-baseball/black":   "1595032840449-8c20dc28a302",
	"topi-baseball/blue":    "1587859165182-9afc12e90257" + focus(.5, 1.15),
}

// focus memusatkan potongan foto di titik y (0 atas, 1 bawah) dengan perbesaran z.
func focus(y, z float64) string {
	return fmt.Sprintf("?crop=focalpoint&fp-x=0.5&fp-y=%.2f&fp-z=%.2f", y, z)
}

// photoURL membuat URL gambar Unsplash dengan ukuran tertentu.
func photoURL(photo string, w, h int) string {
	sep := "?"
	if strings.Contains(photo, "?") {
		sep = "&"
	}
	return fmt.Sprintf("https://images.unsplash.com/photo-%s%sauto=format&fit=crop&w=%d&h=%d&q=80", photo, sep, w, h)
}

func productPhoto(slug, color string) string { return photoURL(photos[slug+"/"+color], 900, 1125) }
