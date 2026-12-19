package order

import "errors"

var ErrInvalidTotals = errors.New("order: perhitungan total tidak valid")

type Totals struct{ Subtotal, ItemDiscount, ShippingCost, ShippingDiscount, Total int64 }

// ComputeTotals menghitung Total = subtotal - diskon barang + ongkir - diskon ongkir dan menolak
// nilai negatif, diskon yang melebihi pendapatnya, serta subtotal atau total yang tidak positif
// (schema orders mewajibkan subtotal > 0 dan total > 0).
func ComputeTotals(subtotal, itemDiscount, shippingCost, shippingDiscount int64) (Totals, error) {
	switch {
	case subtotal <= 0, itemDiscount < 0, shippingCost < 0, shippingDiscount < 0:
		return Totals{}, ErrInvalidTotals
	case itemDiscount > subtotal, shippingDiscount > shippingCost:
		return Totals{}, ErrInvalidTotals
	}
	t := Totals{subtotal, itemDiscount, shippingCost, shippingDiscount, subtotal - itemDiscount + shippingCost - shippingDiscount}
	if t.Total <= 0 {
		return Totals{}, ErrInvalidTotals
	}
	return t, nil
}
