package payment

import "testing"

func TestRank(t *testing.T) {
	want := map[string]int{
		StatusPending: 0, StatusPaid: 1, StatusFailed: 1, StatusExpired: 1,
		StatusPartiallyRefunded: 2, StatusRefunded: 3, "": -1, "unknown": -1,
	}
	for s, r := range want {
		if got := Rank(s); got != r {
			t.Errorf("Rank(%q) = %d, want %d", s, got, r)
		}
	}
}
