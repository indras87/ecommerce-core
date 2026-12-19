package inventory

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
)

var (
	ErrDeltaOutOfRange = errors.New("inventory: delta out of range")
	ErrNoteLength      = errors.New("inventory: note must be 3 to 255 characters")
)

const maxAdjust = 100000

// Adjust menambah atau mengurangi stok varian dengan catatan wajib. Memakai Apply yang sama dengan checkout.
func Adjust(ctx context.Context, pool *pgxpool.Pool, variantID int64, delta int, note, adminID string) (int32, error) {
	if delta == 0 {
		return 0, ErrZeroDelta
	}
	if delta < -maxAdjust || delta > maxAdjust {
		return 0, ErrDeltaOutOfRange
	}
	note = strings.TrimSpace(note)
	if n := utf8.RuneCountInString(note); n < 3 || n > 255 {
		return 0, ErrNoteLength
	}
	var stock int32
	err := db.WithTx(ctx, pool, func(tx pgx.Tx) (err error) {
		stock, err = Apply(ctx, gen.New(tx), Change{
			VariantID: variantID, Delta: int32(delta), Reason: ReasonAdjustment, AdminUserID: adminID, Note: note,
		})
		return err
	})
	return stock, err
}
