package shipping

import (
	"errors"
	"strings"
	"testing"
)

func validAddress() Address {
	return Address{
		RecipientName: "Budi Santoso", Phone: "081234567890", Address: "Jl. Merdeka No. 1",
		District: "Coblong", City: "Bandung", Province: "Jawa Barat", PostalCode: "40132",
	}
}

func TestAddressValidate(t *testing.T) {
	if err := validAddress().Validate(); err != nil {
		t.Fatalf("alamat valid ditolak: %v", err)
	}
	cases := []struct {
		name, field string
		mutate      func(*Address)
	}{
		{"nama 1 huruf", "recipientName", func(a *Address) { a.RecipientName = "B" }},
		{"nama 101 huruf", "recipientName", func(a *Address) { a.RecipientName = strings.Repeat("a", 101) }},
		{"telepon pendek", "phone", func(a *Address) { a.Phone = "12345" }},
		{"telepon 8 digit", "phone", func(a *Address) { a.Phone = "08123456" }},
		{"telepon 16 digit", "phone", func(a *Address) { a.Phone = "0812345678901234" }},
		{"telepon bukan digit", "phone", func(a *Address) { a.Phone = "0812-3456-78" }},
		{"telepon awalan salah", "phone", func(a *Address) { a.Phone = "181234567890" }},
		{"alamat pendek", "address", func(a *Address) { a.Address = "Jl." }},
		{"alamat 256", "address", func(a *Address) { a.Address = strings.Repeat("a", 256) }},
		{"kecamatan pendek", "district", func(a *Address) { a.District = "x" }},
		{"kota pendek", "city", func(a *Address) { a.City = "" }},
		{"provinsi panjang", "province", func(a *Address) { a.Province = strings.Repeat("a", 101) }},
		{"kode pos 3 digit", "postalCode", func(a *Address) { a.PostalCode = "123" }},
		{"kode pos huruf", "postalCode", func(a *Address) { a.PostalCode = "4013a" }},
		{"nama spasi saja", "recipientName", func(a *Address) { a.RecipientName = "   " }},
		{"alamat spasi saja", "address", func(a *Address) { a.Address = "      " }},
		{"kecamatan spasi saja", "district", func(a *Address) { a.District = "   " }},
		{"kota spasi saja", "city", func(a *Address) { a.City = "   " }},
		{"provinsi spasi saja", "province", func(a *Address) { a.Province = "   " }},
		{"nama berisi NUL", "recipientName", func(a *Address) { a.RecipientName = "Bu\x00di" }},
		{"alamat berisi NUL", "address", func(a *Address) { a.Address = "Jl. Merdeka\x00 1" }},
		{"kecamatan berisi NUL", "district", func(a *Address) { a.District = "Cob\x00long" }},
		{"kota berisi NUL", "city", func(a *Address) { a.City = "Band\x00ung" }},
		{"provinsi berisi NUL", "province", func(a *Address) { a.Province = "Jawa\x00 Barat" }},
		{"area id berisi NUL", "areaId", func(a *Address) { a.AreaID = "a\x00b" }},
		{"alamat berisi baris baru", "address", func(a *Address) { a.Address = "Jl. Merdeka\n1" }},
		{"area id panjang", "areaId", func(a *Address) { a.AreaID = strings.Repeat("a", 101) }},
	}
	for _, c := range cases {
		a := validAddress()
		c.mutate(&a)
		var ve *ValidationError
		if err := a.Validate(); !errors.As(err, &ve) || ve.Field != c.field {
			t.Errorf("%s: want error di %s, got %v", c.name, c.field, err)
		}
	}
	for _, ok := range []func(*Address){
		func(a *Address) { a.Phone = "6281234567890" },
		func(a *Address) { a.Phone = "081234567" },
		func(a *Address) { a.AreaID = strings.Repeat("a", 100) },
		func(a *Address) { a.RecipientName = "Bu" },
	} {
		a := validAddress()
		ok(&a)
		if err := a.Validate(); err != nil {
			t.Errorf("batas valid ditolak: %v", err)
		}
	}
}

func TestRank(t *testing.T) {
	order := []Status{StatusPending, StatusShipped, StatusInTransit, StatusDelivered, StatusFailed}
	for i, s := range order {
		if Rank(s) != i {
			t.Errorf("Rank(%s) = %d, want %d", s, Rank(s), i)
		}
	}
	if Rank("xyz") != -1 {
		t.Error("status tak dikenal harus -1")
	}
}
