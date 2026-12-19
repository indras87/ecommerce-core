package order

import (
	"errors"
	"testing"
)

var allStatuses = []Status{PendingPayment, Paid, Shipped, Delivered, Cancelled, Refunded}

func TestCanTransitionAllPairs(t *testing.T) {
	allowed := map[[2]Status]bool{
		{PendingPayment, Paid}: true, {PendingPayment, Cancelled}: true,
		{Paid, Shipped}: true, {Paid, Refunded}: true,
		{Shipped, Delivered}: true, {Shipped, Refunded}: true,
		{Delivered, Refunded}: true,
	}
	for _, from := range allStatuses {
		for _, to := range allStatuses {
			if got, want := CanTransition(from, to), allowed[[2]Status{from, to}]; got != want {
				t.Errorf("%s → %s: got %v, want %v", from, to, got, want)
			}
		}
	}
	if CanTransition("bogus", Paid) || CanTransition(Paid, "bogus") {
		t.Error("status tak dikenal harus ditolak")
	}
}

func TestTransitionError(t *testing.T) {
	if err := Transition(PendingPayment, Paid); err != nil {
		t.Fatal(err)
	}
	err := Transition(Paid, Cancelled)
	if !errors.Is(err, ErrInvalidTransition) || err.Error() != "transisi status order tidak valid: paid → cancelled" {
		t.Fatalf("got %v", err)
	}
}

func TestComputeTotals(t *testing.T) {
	cases := []struct {
		name                   string
		sub, item, ship, shipD int64
		want                   int64
	}{
		{"tanpa diskon", 198000, 0, 15000, 0, 213000},
		{"diskon barang", 198000, 19800, 15000, 0, 193200},
		{"diskon ongkir", 198000, 0, 15000, 15000, 198000},
		{"keduanya", 198000, 19800, 15000, 5000, 188200},
		{"ongkir nol", 50000, 0, 0, 0, 50000},
		{"diskon barang penuh, ongkir dibayar", 50000, 50000, 10000, 0, 10000},
	}
	for _, c := range cases {
		got, err := ComputeTotals(c.sub, c.item, c.ship, c.shipD)
		if err != nil || got.Total != c.want || got.Subtotal != c.sub || got.ItemDiscount != c.item || got.ShippingCost != c.ship || got.ShippingDiscount != c.shipD {
			t.Errorf("%s: %+v %v, want total %d", c.name, got, err, c.want)
		}
	}
}

func TestComputeTotalsRejectsInvalid(t *testing.T) {
	cases := map[string][4]int64{
		"total nol":                      {50000, 50000, 0, 0},
		"total nol dengan ongkir gratis": {50000, 50000, 10000, 10000},
		"subtotal nol":                   {0, 0, 10000, 0},
		"subtotal negatif":               {-1, 0, 0, 0},
		"diskon barang negatif":          {1000, -1, 0, 0},
		"ongkir negatif":                 {1000, 0, -1, 0},
		"diskon ongkir negatif":          {1000, 0, 0, -1},
		"diskon barang > subtotal":       {1000, 1001, 0, 0},
		"diskon ongkir > ongkir":         {1000, 0, 500, 501},
	}
	for name, c := range cases {
		if got, err := ComputeTotals(c[0], c[1], c[2], c[3]); !errors.Is(err, ErrInvalidTotals) || got != (Totals{}) {
			t.Errorf("%s: %+v %v", name, got, err)
		}
	}
}
