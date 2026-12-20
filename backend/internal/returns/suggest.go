package returns

import "math/big"

// Line adalah satu baris item retur: harga satuan snapshot order dan jumlah yang diretur.
type Line struct {
	UnitPrice int64
	Quantity  int
}

// SuggestRefund menghitung saran refund pro-rata (PLAN.md bagian 8.9): per baris
// floor(UnitPrice × Quantity × (subtotal − itemDiscount) / subtotal), dijumlahkan lalu dibatasi remaining
// (sisa yang bisa direfund) dan minimal 0. Ongkir tidak ikut. Perkalian dilakukan dulu, pembagian terakhir,
// dengan math/big agar tidak overflow.
func SuggestRefund(subtotal, itemDiscount int64, items []Line, remaining int64) int64 {
	if subtotal <= 0 || remaining <= 0 {
		return 0
	}
	net := big.NewInt(max(subtotal-itemDiscount, 0))
	div := big.NewInt(subtotal)
	sum := new(big.Int)
	for _, it := range items {
		if it.UnitPrice <= 0 || it.Quantity <= 0 {
			continue
		}
		v := new(big.Int).Mul(big.NewInt(it.UnitPrice), big.NewInt(int64(it.Quantity)))
		v.Mul(v, net)
		sum.Add(sum, v.Quo(v, div)) // Quo membulatkan ke nol; semua operan tidak negatif
	}
	if !sum.IsInt64() || sum.Int64() > remaining {
		return remaining
	}
	return sum.Int64()
}
