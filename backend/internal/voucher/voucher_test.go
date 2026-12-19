package voucher

import (
	"testing"
	"time"
)

var (
	t0   = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	t1   = t0.AddDate(0, 1, 0)
	base = Voucher{Code: "DISKON", Type: TypePercentage, Value: 10, StartsAt: t0, EndsAt: t1, IsActive: true}
	pint = func(n int64) *int64 { return &n }
)

func TestValidateErrorCodes(t *testing.T) {
	tests := []struct {
		name                   string
		mutate                 func(*Voucher)
		now                    time.Time
		subtotal, usedT, usedU int64
		code                   string
	}{
		{"tidak aktif", func(v *Voucher) { v.IsActive = false }, t0, 1000, 0, 0, "voucher_inactive"},
		{"belum mulai", func(v *Voucher) {}, t0.Add(-time.Second), 1000, 0, 0, "voucher_not_started"},
		{"kedaluwarsa", func(v *Voucher) {}, t1.Add(time.Second), 1000, 0, 0, "voucher_expired"},
		{"minimum belanja", func(v *Voucher) { v.MinSubtotal = 5000 }, t0, 4999, 0, 0, "voucher_min_subtotal"},
		{"kuota total", func(v *Voucher) { v.UsageLimit = pint(3) }, t0, 1000, 3, 0, "voucher_usage_limit"},
		{"kuota per user", func(v *Voucher) { v.PerUserLimit = pint(1) }, t0, 1000, 0, 1, "voucher_user_limit"},
	}
	for _, tt := range tests {
		v := base
		tt.mutate(&v)
		err := Validate(v, tt.now, tt.subtotal, tt.usedT, tt.usedU)
		if err == nil || err.Code != tt.code || err.Message == "" {
			t.Errorf("%s: got %+v, want %s", tt.name, err, tt.code)
		}
	}
	if err := Validate(base, t0, 1000, 0, 0); err != nil {
		t.Fatalf("voucher valid ditolak: %v", err)
	}
	if ErrNotFound.Code != "voucher_not_found" || ErrNotFound.Message != "Kode voucher tidak ditemukan" {
		t.Errorf("voucher_not_found: %+v", ErrNotFound)
	}
}

func TestValidateOrderAndBoundary(t *testing.T) {
	v := base
	v.IsActive = false
	v.MinSubtotal = 999999
	if err := Validate(v, t0.Add(-time.Hour), 1, 0, 0); err == nil || err.Code != "voucher_inactive" {
		t.Errorf("aktif harus dicek lebih dulu: %+v", err)
	}
	if err := Validate(base, t1, 1000, 0, 0); err != nil {
		t.Errorf("now == EndsAt masih berlaku: %v", err)
	}
	if err := Validate(base, t0, 1000, 0, 0); err != nil {
		t.Errorf("now == StartsAt sudah berlaku: %v", err)
	}
	v = base
	v.UsageLimit = pint(3)
	if err := Validate(v, t0, 1000, 2, 0); err != nil {
		t.Errorf("kuota 2 dari 3 harus lolos: %v", err)
	}
}

func TestComputeAllTypes(t *testing.T) {
	pct := base
	if d, s := Compute(pct, 123456, 20000); d != 12345 || s != 0 {
		t.Errorf("10%% dari 123456: %d %d", d, s)
	}
	capped := base
	capped.MaxDiscount = pint(5000)
	if d, _ := Compute(capped, 123456, 0); d != 5000 {
		t.Errorf("max_discount memotong: %d", d)
	}
	fixed := Voucher{Type: TypeFixed, Value: 50000}
	if d, _ := Compute(fixed, 30000, 0); d != 30000 {
		t.Errorf("fixed dibatasi subtotal: %d", d)
	}
	if d, _ := Compute(fixed, 80000, 0); d != 50000 {
		t.Errorf("fixed: %d", d)
	}
	free := Voucher{Type: TypeFreeShipping}
	if _, s := Compute(free, 80000, 15000); s != 15000 {
		t.Errorf("gratis ongkir: %d", s)
	}
	free.MaxDiscount = pint(10000)
	if _, s := Compute(free, 80000, 15000); s != 10000 {
		t.Errorf("gratis ongkir dibatasi max: %d", s)
	}
	if d, s := Compute(free, 80000, 0); d != 0 || s != 0 {
		t.Errorf("ongkir nol: %d %d", d, s)
	}
}

func TestComputeNeverExceeds(t *testing.T) {
	full := Voucher{Type: TypePercentage, Value: 100}
	if d, _ := Compute(full, 77777, 0); d != 77777 {
		t.Errorf("100%% tidak boleh melebihi subtotal: %d", d)
	}
	big := Voucher{Type: TypeFixed, Value: 1 << 40}
	if d, _ := Compute(big, 500, 0); d != 500 {
		t.Errorf("fixed besar: %d", d)
	}
	if d, s := Compute(Voucher{Type: "tidak-dikenal"}, 500, 100); d != 0 || s != 0 {
		t.Errorf("tipe tak dikenal: %d %d", d, s)
	}
}

func TestComputeNoOverflow(t *testing.T) {
	v := Voucher{Type: TypePercentage, Value: 100}
	const subtotal int64 = 9e12
	if d, _ := Compute(v, subtotal, 0); d != subtotal {
		t.Errorf("100%% dari 9e12: %d", d)
	}
	v.Value = 37
	if d, _ := Compute(v, subtotal, 0); d != 3330000000000 {
		t.Errorf("37%% dari 9e12: %d", d)
	}
	huge := int64(9e17)
	v.Value = 100
	if d, _ := Compute(v, huge, 0); d != huge {
		t.Errorf("subtotal besar: %d", d)
	}
}

func TestNormalizeCode(t *testing.T) {
	if got := NormalizeCode("  hemat10 "); got != "HEMAT10" {
		t.Fatalf("got %q", got)
	}
}
