package returns_test

import (
	"math"
	"testing"

	"ecommerce-core/backend/internal/returns"
)

func TestSuggestRefundProRata(t *testing.T) {
	cases := []struct {
		name               string
		subtotal, discount int64
		lines              []returns.Line
		remaining, want    int64
	}{
		{"tanpa voucher, 2 dari 3 item", 297000, 0, []returns.Line{{99000, 2}}, 1_000_000, 198000},
		{"diskon 10% dibulatkan ke bawah", 199000, 19900, []returns.Line{{99000, 1}}, 1_000_000, 89100}, // 99000×179100/199000 = 89100,50…
		{"contoh PLAN 8.9", 198000, 19800, []returns.Line{{99000, 1}}, 1_000_000, 89100},
		{"beberapa baris dijumlahkan per baris", 100, 1, []returns.Line{{33, 1}, {33, 1}, {34, 1}}, 1_000_000, 32 + 32 + 33},
		{"dibatasi sisa", 198000, 0, []returns.Line{{99000, 2}}, 150000, 150000},
		{"sisa nol", 198000, 0, []returns.Line{{99000, 1}}, 0, 0},
		{"sisa negatif", 198000, 0, []returns.Line{{99000, 1}}, -5, 0},
		{"subtotal nol", 0, 0, []returns.Line{{99000, 1}}, 1000, 0},
		{"tanpa item", 198000, 0, nil, 1000, 0},
		{"baris tidak valid diabaikan", 198000, 0, []returns.Line{{0, 1}, {99000, 0}, {-5, 3}}, 1000, 0},
	}
	for _, c := range cases {
		if got := returns.SuggestRefund(c.subtotal, c.discount, c.lines, c.remaining); got != c.want {
			t.Errorf("%s: got %d want %d", c.name, got, c.want)
		}
	}
}

func TestSuggestRefundCappedByRemaining(t *testing.T) {
	if got := returns.SuggestRefund(1000, 0, []returns.Line{{1000, 1}}, 400); got != 400 {
		t.Fatalf("got %d", got)
	}
}

func TestSuggestRefundNoOverflow(t *testing.T) {
	// UnitPrice × Quantity × net melebihi int64 (≈ 1e8 × 1e5 × 1e13); hasil tetap benar dan dibatasi sisa.
	big := int64(10_000_000_000_000)
	if got := returns.SuggestRefund(big, big/10, []returns.Line{{100_000_000, 100000}}, math.MaxInt64); got != 9_000_000_000_000 {
		// net/subtotal = 0,9 → 1e13 × 0,9
		t.Fatalf("got %d", got)
	}
	if got := returns.SuggestRefund(1, 0, []returns.Line{{math.MaxInt64, math.MaxInt32}}, math.MaxInt64); got != math.MaxInt64 {
		t.Fatalf("hasil di atas int64 harus dibatasi sisa: %d", got)
	}
}
