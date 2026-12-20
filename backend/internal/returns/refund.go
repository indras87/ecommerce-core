package returns

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"

	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/refund"
)

// RefundReturn membuat refund dari retur received. amount nil memakai saran pro-rata; reason kosong memakai
// "Retur #<id>". Restock sudah dilakukan saat barang diterima, jadi refund ini tidak me-restock. Retur menjadi
// refunded oleh modul refund hanya setelah refund succeeded; refund pending atau failed tidak mengubahnya.
func (s *Service) RefundReturn(ctx context.Context, id int64, amount *int64, reason, adminID string) (refund.Refund, error) {
	q := gen.New(s.Pool)
	rr, err := q.GetReturnByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return refund.Refund{}, ErrNotFound
	}
	if err != nil {
		return refund.Refund{}, err
	}
	if rr.Status != StatusReceived {
		return refund.Refund{}, ErrInvalidState
	}
	if reason == "" {
		reason = "Retur #" + strconv.FormatInt(id, 10)
	}
	var amt int64
	if amount != nil {
		amt = *amount
	} else {
		o, err := q.GetOrderByID(ctx, rr.OrderID)
		if err != nil {
			return refund.Refund{}, err
		}
		if _, amt, err = suggestFor(ctx, q, rr, o); err != nil {
			return refund.Refund{}, err
		}
		if amt < 1 {
			return refund.Refund{}, ErrRefundExceeds
		}
	}
	res, err := s.Refunds.Create(ctx, refund.CreateInput{OrderID: rr.OrderID, Amount: amt, Reason: reason, ReturnRequestID: &id, AdminUserID: adminID})
	switch {
	case errors.Is(err, refund.ErrReturnNotReceived):
		return refund.Refund{}, ErrInvalidState
	case errors.Is(err, refund.ErrReturnRefundExists):
		return refund.Refund{}, ErrRefundExists
	case errors.Is(err, refund.ErrExceedsRemaining):
		return refund.Refund{}, ErrRefundExceeds
	}
	return res, err
}
