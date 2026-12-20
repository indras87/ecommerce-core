package returns

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
)

func itoa(n int) string { return strconv.Itoa(n) }

type SubmitItem struct {
	OrderItemID int64
	Quantity    int
}

type SubmitInput struct {
	Items       []SubmitItem
	Reason      string
	Description string
	PhotoURLs   []string
}

const maxPhotos = 3

func (s *Service) validPhoto(raw string) bool {
	if s.CloudinaryCloud == "" || len(raw) > 500 || !strings.HasPrefix(raw, "https://res.cloudinary.com/"+s.CloudinaryCloud+"/") {
		return false
	}
	u, err := url.Parse(raw)
	// Host persis, tanpa userinfo, dan tanpa spasi atau karakter kontrol.
	return err == nil && u.Scheme == "https" && u.Host == "res.cloudinary.com" && u.User == nil &&
		!strings.ContainsFunc(raw, func(r rune) bool { return r <= ' ' || r == 0x7f })
}

func (s *Service) validateSubmit(in *SubmitInput) error {
	if n := len(in.Items); n < 1 || n > 50 {
		return invalid("items", "harus 1 sampai 50 item")
	}
	seen := make(map[int64]bool, len(in.Items))
	for _, it := range in.Items {
		if it.OrderItemID < 1 || it.Quantity < 1 || it.Quantity > 100000 {
			return invalid("items", "orderItemId dan quantity tidak valid")
		}
		if seen[it.OrderItemID] {
			return invalid("items", "orderItemId tidak boleh ganda")
		}
		seen[it.OrderItemID] = true
	}
	if !slices.Contains(reasons, in.Reason) {
		return invalid("reason", "tidak dikenal")
	}
	d, err := cleanText("description", in.Description, 10, 1000)
	if err != nil {
		return err
	}
	in.Description = d
	if len(in.PhotoURLs) > maxPhotos {
		return invalid("photoUrls", "maksimal 3 foto")
	}
	for _, p := range in.PhotoURLs {
		if !s.validPhoto(p) {
			return ErrInvalidPhotoURL
		}
	}
	return nil
}

// Submit mengajukan retur untuk order delivered milik userID. Order milik orang lain atau yang tidak ada
// menghasilkan ErrNotFound (D15). Batas waktu dihitung dari delivered_at dan inklusif.
func (s *Service) Submit(ctx context.Context, userID string, orderID int64, in SubmitInput) (int64, error) {
	if err := s.validateSubmit(&in); err != nil {
		return 0, err
	}
	var (
		returnID int64
		msg      mail.Message
	)
	err := db.WithTx(ctx, s.Pool, func(tx pgx.Tx) error {
		q := gen.New(tx)
		o, err := q.GetOrderForUpdate(ctx, orderID)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && o.UserID != userID) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if order.Status(o.Status) != order.Delivered || !o.DeliveredAt.Valid {
			return ErrOrderNotReturnable
		}
		deadline := o.DeliveredAt.Time.Add(time.Duration(s.ReturnWindowDays) * 24 * time.Hour)
		if s.Clock().After(deadline) {
			return ErrWindowClosed
		}
		existing, err := q.ListReturnsByOrder(ctx, o.ID)
		if err != nil {
			return err
		}
		for _, r := range existing {
			switch r.Status { // sama dengan indeks unik retur aktif
			case StatusRequested, StatusApproved, StatusShippedBack, StatusReceived:
				return ErrAlreadyActive
			}
		}
		items, err := q.ListOrderItems(ctx, o.ID)
		if err != nil {
			return err
		}
		bought := make(map[int64]int64, len(items))
		for _, it := range items {
			bought[it.ID] = int64(it.Quantity)
		}
		returned, err := q.SumReturnedQtyByOrderItem(ctx, o.ID)
		if err != nil {
			return err
		}
		used := make(map[int64]int64, len(returned))
		for _, r := range returned {
			used[r.OrderItemID] = r.Quantity
		}
		for _, it := range in.Items {
			b, ok := bought[it.OrderItemID]
			if !ok {
				return invalid("items", "item bukan milik order")
			}
			if int64(it.Quantity) > b-used[it.OrderItemID] {
				return ErrQuantityExceeds
			}
		}
		photos := in.PhotoURLs
		if photos == nil {
			photos = []string{}
		}
		returnID, err = q.InsertReturn(ctx, gen.InsertReturnParams{OrderID: o.ID, UserID: userID, Reason: in.Reason, Description: in.Description, PhotoUrls: photos})
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAlreadyActive
		}
		if err != nil {
			return err
		}
		for _, it := range in.Items {
			if err := q.InsertReturnItem(ctx, gen.InsertReturnItemParams{ReturnRequestID: returnID, OrderItemID: it.OrderItemID, Quantity: int32(it.Quantity)}); err != nil {
				return err
			}
		}
		if err := order.AddEvent(ctx, q, o.ID, order.EventReturnRequested, map[string]any{"returnId": returnID}); err != nil {
			return err
		}
		msg = mail.ReturnRequested(o.CustomerEmail, returnID)
		return nil
	})
	if err != nil {
		return 0, err
	}
	mail.SendBestEffort(ctx, s.Mailer, msg)
	return returnID, nil
}
