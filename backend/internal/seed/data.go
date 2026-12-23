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

// moreProducts melengkapi tiap kategori jadi 5 produk. Yang terakhir tampil paling dulu di store.
func moreProducts() []product {
	return []product{
		{"Ikat Pinggang", "ikat-pinggang", "Ikat pinggang kulit", "Ikat pinggang kulit dengan gesper logam.", "aksesoris", 250, []variant{
			{"m", "brown", 149000, 20}, {"l", "brown", 149000, 15}, {"m", "blue", 159000, 10},
		}},
		{"Sepatu Loafer", "sepatu-loafer", "Loafer kulit tanpa tali", "Loafer kulit untuk kerja dan acara santai.", "sepatu", 900, []variant{
			{"40", "brown", 459000, 8}, {"41", "brown", 459000, 10}, {"42", "black", 459000, 9},
		}},
		{"Kacamata Hitam", "kacamata-hitam", "Kacamata lensa gelap", "Kacamata hitam dengan bingkai ringan.", "aksesoris", 60, []variant{
			{"m", "black", 99000, 30}, {"m", "green", 109000, 18},
		}},
		{"Sepatu Lari", "sepatu-lari", "Sepatu lari ringan", "Sepatu lari dengan sol empuk dan lubang udara.", "sepatu", 700, []variant{
			{"40", "white", 499000, 12}, {"41", "white", 499000, 14}, {"42", "gray", 479000, 11},
		}},
		{"Celana Pendek", "celana-pendek", "Celana pendek santai", "Celana pendek ringan di atas lutut.", "celana", 300, []variant{
			{"m", "green", 139000, 20}, {"l", "green", 139000, 16}, {"l", "blue", 139000, 14}, {"m", "white", 139000, 9},
		}},
		{"Kaos Lengan Panjang", "kaos-lengan-panjang", "Kaos katun lengan panjang", "Kaos lengan panjang berbahan katun.", "kaos", 250, []variant{
			{"m", "white", 139000, 22}, {"l", "white", 139000, 18}, {"l", "black", 139000, 20},
		}},
		{"Kaos Polo", "kaos-polo", "Kaos polo berkerah", "Kaos polo dengan kerah dan kancing depan.", "kaos", 240, []variant{
			{"m", "black", 159000, 18}, {"l", "black", 159000, 15}, {"m", "white", 159000, 12}, {"l", "purple", 159000, 8},
		}},
		{"Celana Kargo", "celana-kargo", "Celana kargo banyak saku", "Celana kargo longgar dengan saku samping.", "celana", 650, []variant{
			{"m", "brown", 279000, 15}, {"l", "brown", 279000, 12}, {"l", "black", 279000, 17},
		}},
		{"Sepatu Boots", "sepatu-boots", "Boots semata kaki", "Boots kulit semata kaki dengan sol tebal.", "sepatu", 1500, []variant{
			{"40", "brown", 599000, 7}, {"41", "brown", 599000, 9}, {"41", "black", 579000, 6},
		}},
		{"Tas Kanvas", "tas-kanvas", "Tas jinjing kanvas", "Tas jinjing kanvas untuk belanja dan harian.", "aksesoris", 200, []variant{
			{"m", "white", 79000, 40}, {"m", "black", 79000, 35},
		}},
		{"Kaos Garis", "kaos-garis", "Kaos motif garis", "Kaos katun bermotif garis mendatar.", "kaos", 210, []variant{
			{"m", "black", 119000, 24}, {"l", "black", 119000, 20}, {"m", "green", 119000, 15},
		}},
		{"Celana Jeans", "celana-jeans", "Jeans denim biru", "Celana jeans denim potongan lurus.", "celana", 750, []variant{
			{"34", "blue", 299000, 14}, {"36", "blue", 299000, 18}, {"38", "blue", 319000, 10},
		}},
		{"Sepatu Kanvas", "sepatu-kanvas", "Sepatu kanvas bertali", "Sepatu kanvas ringan dengan sol karet.", "sepatu", 800, []variant{
			{"40", "red", 249000, 13}, {"41", "blue", 249000, 16}, {"42", "black", 249000, 12},
		}},
		{"Kupluk Rajut", "kupluk-rajut", "Kupluk rajut hangat", "Kupluk rajut lentur untuk cuaca dingin.", "aksesoris", 90, []variant{
			{"m", "blue", 69000, 28}, {"m", "yellow", 69000, 16}, {"m", "black", 69000, 22},
		}},
	}
}

// photos berisi foto Unsplash per "slug/warna": ID foto dan potongan gambar bila perlu. Kredit: docs/KREDIT_FOTO.md.
var photos = map[string]string{
	"kaos-polos/white":          "1722310752951-4d459d28c678",
	"kaos-polos/black":          "1622383129198-dacbb32854b5",
	"kaos-grafis/red":           "1794151090062-b698fa0fa93f" + focus(.62, 1.5),
	"kaos-grafis/blue":          "1554413186-19ecba65e476" + focus(.75, 1.25),
	"celana-chino/brown":        "1796922332378-a8015567742b",
	"celana-chino/black":        "1584865288642-42078afe6942" + focus(.66, 1.35),
	"celana-jogger/gray":        "1789110520164-2389992e5d0f",
	"celana-jogger/black":       "1590759483822-b2fee5aa6bd3" + focus(.75, 1.7),
	"sepatu-sneakers/white":     "1625860191460-10a66c7384fb",
	"sepatu-sneakers/black":     "1653868248894-fd2882c61524",
	"topi-baseball/black":       "1595032840449-8c20dc28a302",
	"topi-baseball/blue":        "1587859165182-9afc12e90257" + focus(.5, 1.15),
	"ikat-pinggang/brown":       "1664286074176-5206ee5dc878",
	"ikat-pinggang/blue":        "1664286074240-d7059e004dff",
	"sepatu-loafer/brown":       "1616406432452-07bc5938759d",
	"sepatu-loafer/black":       "1760616172899-0681b97a2de3" + focus(.6, 1.3),
	"kacamata-hitam/black":      "1584036553516-bf83210aa16c",
	"kacamata-hitam/green":      "1653038282408-13b605af0ef7",
	"sepatu-lari/white":         "1560769629-975ec94e6a86",
	"sepatu-lari/gray":          "1491553895911-0055eca6402d",
	"celana-pendek/green":       "1621496503717-095a410e1566" + focus(.6, 1.9),
	"celana-pendek/blue":        "1534614971-6be99a7a3ffd",
	"celana-pendek/white":       "1697319452360-ee47502e39f6" + focus(.6, 1.6),
	"kaos-lengan-panjang/white": "1671438118257-cefa6c86fd50",
	"kaos-lengan-panjang/black": "1618354691551-44de113f0164",
	"kaos-polo/black":           "1625910513413-c23b8bb81cba",
	"kaos-polo/white":           "1671438118097-479e63198629",
	"kaos-polo/purple":          "1775816364124-b305f2b06ce7" + focus(.35, 1.25),
	"celana-kargo/brown":        "1776153627325-a5950e50b33a" + focus(.75, 1.5),
	"celana-kargo/black":        "1548883354-7622d03aca27",
	"sepatu-boots/brown":        "1608256246200-53e635b5b65f",
	"sepatu-boots/black":        "1605732440685-d0654d81aa30",
	"tas-kanvas/white":          "1630381260512-e3fe55c11973",
	"tas-kanvas/black":          "1572196284554-4e321b0e7e0b" + focus(.55, 1.4),
	"kaos-garis/black":          "1768696081821-426e320a387e",
	"kaos-garis/green":          "1793083873552-c3cfa5363647",
	"celana-jeans/blue":         "1714143136372-ddaf8b606da7",
	"sepatu-kanvas/red":         "1650320079970-b4ee8f0dae33",
	"sepatu-kanvas/blue":        "1496202703211-aa28e9500c30" + focus(.75, 1.4),
	"sepatu-kanvas/black":       "1641997465126-c73cc4070337",
	"kupluk-rajut/blue":         "1648483092137-6e63796c8b06",
	"kupluk-rajut/yellow":       "1576529598261-96e376f6aabb",
	"kupluk-rajut/black":        "1618354691792-d1d42acfd860",
}

// galleries berisi foto tambahan per produk, supaya tiap produk punya 5 foto bersama foto per warna.
var galleries = map[string][]string{
	"kaos-polos":          {"1521572163474-6864f9cf17ab", "1651761179569-4ba2aa054997", "1622445275463-afa2ab738c34"},
	"kaos-grafis":         {"1527719197793-6b777854108d", "1778426140719-26f148a046ce", "1628730992773-5185cc8efca9"},
	"kaos-garis":          {"1768696081925-9ba14856b13c", "1789110854245-20cc83c4ec51", "1794345681886-c9696d87699c"},
	"kaos-lengan-panjang": {"1669791777188-301b370d05f8", "1669791777201-f297000cbd8a", "1620799140408-edc6dcb6d633"},
	"kaos-polo":           {"1625910513399-c9fcba54338c", "1625910513520-bed0389ce32f"},
	"celana-chino":        {"1791573391881-98b6b072e7ff" + focus(.65, 1.3), "1788380945240-6a630ade7d2e", "1584864783592-f1d6d4fcd1d0"},
	"celana-jogger":       {"1602573991155-21f0143bb45c", "1590330297626-d7aff25a0431" + focus(.65, 1.9), "1506629082955-511b1aa562c8"},
	"celana-jeans":        {"1602293589930-45aad59ba3ab", "1598554747436-c9293d6a588f", "1637069585336-827b298fe84a", "1645859610425-f0f4177df5f0"},
	"celana-pendek":       {"1740512922260-543b1b83c986", "1591678495920-daa30e3d2c38" + focus(.65, 1.5)},
	"celana-kargo":        {"1766575696324-5b65330f23c2" + focus(.6, 1.4), "1766575694179-e159f786d2e3" + focus(.65, 1.5), "1785088559550-23875679b825"},
	"sepatu-sneakers":     {"1544441892-794166f1e3be", "1626379625260-7111605463e8", "1622760806364-5ccac8096b59"},
	"sepatu-lari":         {"1597892657493-6847b9640bac", "1571008887538-b36bb32f4571", "1560769629-975ec94e6a86" + focus(.7, 1.9)},
	"sepatu-kanvas":       {"1700673698394-270378d1a70d", "1562105962-2fbaaf107fe3"},
	"sepatu-boots":        {"1534233650908-b471f2350922", "1599012307605-23a0ebe4d321", "1706587161985-abec97ad6af8"},
	"sepatu-loafer":       {"1615979474401-8a6a344de5bd", "1777987601447-266e128de448", "1676121270762-47c8d3a7b9d5"},
	"topi-baseball":       {"1521369909029-2afed882baee", "1534215754734-18e55d13e346", "1622445275576-721325763afe"},
	"tas-kanvas":          {"1574365569389-a10d488ca3fb", "1663573690125-d326a87a2535", "1623222403596-d0255da44c0b"},
	"kacamata-hitam":      {"1653038282189-803202722a05" + focus(.42, 1.8), "1600024914363-d9bf85e438f0", "1599838082471-71ca4aa8e0c8"},
	"kupluk-rajut":        {"1648483066215-e00f37a9e26f", "1606453914790-b9be7cdb321f"},
	"ikat-pinggang":       {"1664285612706-b32633c95820", "1711443982852-b3df5c563448", "1784832555222-230841ae7b34"},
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

// galleryPhotos berukuran lebih besar daripada foto per warna karena dibuka layar penuh.
func galleryPhotos(slug string) []string {
	urls := make([]string, len(galleries[slug]))
	for i, id := range galleries[slug] {
		urls[i] = photoURL(id, 1200, 1500)
	}
	return urls
}
