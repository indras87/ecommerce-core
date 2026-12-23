package dummy

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// method adalah satu pilihan di halaman simulasi. Daftarnya meniru halaman Midtrans supaya alur
// pelanggan bisa dicoba tanpa akun payment gateway.
type method struct {
	ID, Name, Tag, Hint, CodeLabel string
	Steps                          []string
	URL                            string // diisi saat halaman dibuat
}

type group struct {
	Name    string
	Methods []method
}

func bank(id, name string) method {
	return method{ID: id + "_va", Name: name + " Virtual Account", Tag: name, Hint: "Transfer dari ATM, m-banking, atau internet banking", CodeLabel: "Nomor virtual account (contoh)",
		Steps: []string{"Buka aplikasi atau ATM " + name + ".", "Pilih pembayaran virtual account.", "Masukkan nomor di atas dan pastikan jumlahnya sesuai."}}
}

func wallet(id, name string) method {
	return method{ID: id, Name: name, Tag: name, Hint: "Bayar dari aplikasi " + name,
		Steps: []string{"Aplikasi " + name + " akan terbuka di ponsel Anda.", "Periksa jumlahnya, lalu masukkan PIN di aplikasi."}}
}

func store(id, name string) method {
	return method{ID: id, Name: name, Tag: name, Hint: "Bayar tunai di kasir", CodeLabel: "Kode pembayaran (contoh)",
		Steps: []string{"Datang ke kasir " + name + ".", "Sebutkan pembayaran online dan tunjukkan kode di atas.", "Simpan struk sebagai bukti."}}
}

func groups() []group {
	return []group{
		{"QRIS", []method{{ID: "qris", Name: "QRIS", Tag: "QRIS", Hint: "Pindai dengan aplikasi bank atau e-wallet apa pun",
			Steps: []string{"Buka aplikasi bank atau e-wallet.", "Pindai kode QR di atas.", "Periksa jumlahnya, lalu bayar."}}}},
		{"Transfer bank", []method{bank("bca", "BCA"), bank("bni", "BNI"), bank("bri", "BRI"), bank("mandiri", "Mandiri")}},
		{"E-wallet", []method{wallet("gopay", "GoPay"), wallet("ovo", "OVO"), wallet("dana", "DANA"), wallet("shopeepay", "ShopeePay")}},
		{"Kartu", []method{{ID: "credit_card", Name: "Kartu kredit atau debit", Tag: "Kartu", Hint: "Visa, Mastercard, JCB",
			Steps: []string{"Di payment gateway sungguhan, data kartu diisi di sini.", "Simulasi ini tidak meminta data kartu. Jangan masukkan nomor kartu Anda di mana pun."}}}},
		{"Gerai", []method{store("alfamart", "Alfamart"), store("indomaret", "Indomaret")}},
	}
}

func findMethod(id string) *method {
	for _, g := range groups() {
		for _, m := range g.Methods {
			if m.ID == id {
				return &m
			}
		}
	}
	return nil
}

// sampleCode membuat nomor contoh 16 angka yang tetap untuk referensi dan metode yang sama.
func sampleCode(reference, id string) string {
	h := sha256.Sum256([]byte(reference + "|" + id))
	digits := "8000"
	for _, b := range h[:12] {
		digits += string('0' + b%10)
	}
	return fmt.Sprintf("%s %s %s %s", digits[:4], digits[4:8], digits[8:12], digits[12:])
}

// sampleQR menggambar pola 25x25 yang mirip kode QR sebagai path SVG. Bukan QR sungguhan.
func sampleQR(reference string) string {
	const n = 25
	var bits []byte
	for i := 0; len(bits) < n*n/8+1; i++ {
		h := sha256.Sum256(fmt.Appendf(nil, "%s#%d", reference, i))
		bits = append(bits, h[:]...)
	}
	// Tiga kotak penanda di sudut, dengan jarak satu modul di sekelilingnya.
	finder := func(x, y int) (dark, inside bool) {
		for _, c := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} {
			dx, dy := x-c[0], y-c[1]
			if dx < -1 || dx > 7 || dy < -1 || dy > 7 {
				continue
			}
			if dx < 0 || dx > 6 || dy < 0 || dy > 6 {
				return false, true
			}
			edge := dx == 0 || dx == 6 || dy == 0 || dy == 6
			core := dx >= 2 && dx <= 4 && dy >= 2 && dy <= 4
			return edge || core, true
		}
		return false, false
	}
	var b strings.Builder
	for y := range n {
		for x := range n {
			dark, inside := finder(x, y)
			if !inside {
				i := y*n + x
				dark = bits[i/8]>>(i%8)&1 == 1
			}
			if dark {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x, y)
			}
		}
	}
	return b.String()
}
