package catalog

import (
	"errors"
	"testing"
)

func TestVariantUpdateValidate(t *testing.T) {
	if err := (VariantUpdate{SKU: "KP-M-BLK", Price: 99000}).Validate(); err != nil {
		t.Fatalf("valid ditolak: %v", err)
	}
	for _, u := range []VariantUpdate{{SKU: "", Price: 1}, {SKU: "A B", Price: 1}, {SKU: "A", Price: 0}, {SKU: "A", Price: 100000001}} {
		var ve *ValidationError
		if err := u.Validate(); !errors.As(err, &ve) {
			t.Errorf("%+v harus ditolak: %v", u, err)
		}
	}
}
