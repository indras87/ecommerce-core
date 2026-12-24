package catalog

import (
	"errors"
	"strings"
	"testing"
)

func validProduct() ProductInput {
	return ProductInput{
		Name: "Kaos Polos", ShortDescription: "Kaos katun nyaman", Description: "Kaos katun 30s",
		CategorySlug: "kaos", WeightGrams: 200,
		Images: map[string]string{"black": "https://res.cloudinary.com/demo/image/upload/a.jpg"},
	}
}

func TestProductValidate(t *testing.T) {
	long := strings.Repeat("a", 121)
	tests := map[string]func(p *ProductInput){
		"nama kosong":              func(p *ProductInput) { p.Name = "   " },
		"nama terlalu panjang":     func(p *ProductInput) { p.Name = long },
		"deskripsi singkat kosong": func(p *ProductInput) { p.ShortDescription = "" },
		"berat nol":                func(p *ProductInput) { p.WeightGrams = 0 },
		"warna tidak dikenal":      func(p *ProductInput) { p.Images = map[string]string{"teal": "https://x.id/a.jpg"} },
		"gambar bukan https":       func(p *ProductInput) { p.Images = map[string]string{"black": "http://x.id/a.jpg"} },
	}
	for name, mutate := range tests {
		p := validProduct()
		mutate(&p)
		var ve *ValidationError
		if err := p.Validate(); !errors.As(err, &ve) {
			t.Errorf("%s: harus ValidationError, got %v", name, err)
		}
	}
	if err := validProduct().Validate(); err != nil {
		t.Fatalf("produk valid ditolak: %v", err)
	}
}

func TestVariantValidate(t *testing.T) {
	ok := VariantInput{SKU: "KP-M-BLK", Size: "m", Color: "black", Price: 99000, Stock: 20}
	if err := ok.Validate(); err != nil {
		t.Fatalf("varian valid ditolak: %v", err)
	}
	bad := map[string]VariantInput{
		"sku spasi":    {SKU: "KP M", Size: "m", Color: "black", Price: 1},
		"sku kosong":   {SKU: "", Size: "m", Color: "black", Price: 1},
		"ukuran salah": {SKU: "A", Size: "xxxl", Color: "black", Price: 1},
		"warna salah":  {SKU: "A", Size: "m", Color: "teal", Price: 1},
		"harga nol":    {SKU: "A", Size: "m", Color: "black", Price: 0},
		"stok negatif": {SKU: "A", Size: "m", Color: "black", Price: 1, Stock: -1},
	}
	for name, v := range bad {
		var ve *ValidationError
		if err := v.Validate(); !errors.As(err, &ve) {
			t.Errorf("%s: harus ValidationError, got %v", name, err)
		}
	}
}

func TestCheckVariants(t *testing.T) {
	images := map[string]string{"black": "https://x.id/a.jpg"}
	dup := []VariantInput{
		{SKU: "A", Size: "m", Color: "black", Price: 1},
		{SKU: "B", Size: "m", Color: "black", Price: 1},
	}
	if err := checkVariants(dup, images); err == nil || !strings.Contains(err.Error(), "ganda") {
		t.Errorf("kombinasi ganda harus ditolak: %v", err)
	}
	noImage := []VariantInput{{SKU: "A", Size: "m", Color: "white", Price: 1}}
	if err := checkVariants(noImage, images); !errors.Is(err, ErrImageRequired) {
		t.Errorf("warna tanpa gambar: %v", err)
	}
	if err := checkVariants(nil, images); err == nil {
		t.Error("tanpa varian harus ditolak")
	}
}

func TestSlugify(t *testing.T) {
	tests := map[string]string{
		"Kaos Polos":        "kaos-polos",
		"  Kaos   Polos!! ": "kaos-polos",
		"Jaket 2025 (Baru)": "jaket-2025-baru",
		"###":               "produk",
	}
	for in, want := range tests {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEscapeLike(t *testing.T) {
	if got := EscapeLike(`100%_\`); got != `100\%\_\\` {
		t.Fatalf("got %q", got)
	}
}

func TestSizeGuideValidation(t *testing.T) {
	for in, ok := range map[string]bool{
		"": true, "A;B\nx;1": true, "A\tB\nx\t1": true, "A;B\n\nx;1\n": true,
		"A;B": false, "A\nx": false, "A;B\nx": false, strings.Repeat("a", 2001): false,
		"A;B\n" + strings.Repeat("x;1\n", 31): false, "1;2;3;4;5;6;7;8;9\n1;2;3;4;5;6;7;8;9": false,
	} {
		s := in
		err := CategoryInput{Name: "K", Slug: "k", SizeGuide: &s}.Validate()
		if (err == nil) != ok {
			t.Errorf("%q: %v", in, err)
		}
	}
}
