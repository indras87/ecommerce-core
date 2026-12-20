// Package returns berisi pengajuan retur oleh pelanggan, review dan penerimaan oleh admin, serta refund dari retur
// (PLAN.md bagian 6.5 dan 8.8). Urutan lock: order → retur → varian (id naik).
package returns

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/refund"
)

// Status retur (tabel return_requests.status).
const (
	StatusRequested   = "requested"
	StatusApproved    = "approved"
	StatusShippedBack = "shipped_back"
	StatusReceived    = "received"
	StatusRefunded    = "refunded"
	StatusRejected    = "rejected"
	StatusCancelled   = "cancelled"
)

// Alasan retur (tabel return_requests.reason).
const (
	ReasonDamaged        = "damaged"
	ReasonWrongItem      = "wrong_item"
	ReasonNotAsDescribed = "not_as_described"
	ReasonSizeIssue      = "size_issue"
	ReasonOther          = "other"
)

var reasons = []string{ReasonDamaged, ReasonWrongItem, ReasonNotAsDescribed, ReasonSizeIssue, ReasonOther}

// ValidStatus melaporkan apakah s adalah status retur yang dikenal.
func ValidStatus(s string) bool {
	switch s {
	case StatusRequested, StatusApproved, StatusShippedBack, StatusReceived, StatusRefunded, StatusRejected, StatusCancelled:
		return true
	}
	return false
}

type Actor string

const (
	Customer Actor = "customer"
	Admin    Actor = "admin"
)

type edge struct {
	from, to string
	actor    Actor
}

// transitions adalah satu-satunya tempat aturan transisi retur (PLAN.md bagian 6.5). received → refunded
// dilakukan modul refund saat refund succeeded, atas nama admin.
var transitions = []edge{
	{StatusRequested, StatusCancelled, Customer},
	{StatusRequested, StatusApproved, Admin},
	{StatusRequested, StatusRejected, Admin},
	{StatusApproved, StatusShippedBack, Customer},
	{StatusShippedBack, StatusReceived, Admin},
	{StatusReceived, StatusRefunded, Admin},
}

// CanTransition melaporkan apakah actor boleh memindahkan retur dari from ke to.
func CanTransition(from, to string, actor Actor) bool {
	for _, e := range transitions {
		if e.from == from && e.to == to && e.actor == actor {
			return true
		}
	}
	return false
}

var (
	ErrNotFound            = errors.New("returns: retur tidak ditemukan")
	ErrOrderNotReturnable  = errors.New("returns: order belum bisa diretur")
	ErrWindowClosed        = errors.New("returns: batas waktu retur sudah lewat")
	ErrAlreadyActive       = errors.New("returns: order sudah punya retur aktif")
	ErrQuantityExceeds     = errors.New("returns: jumlah melebihi yang bisa diretur")
	ErrInvalidPhotoURL     = errors.New("returns: URL foto tidak valid")
	ErrInvalidState        = errors.New("returns: status retur tidak mengizinkan aksi ini")
	ErrDecisionsIncomplete = errors.New("returns: keputusan restock harus mencakup semua item retur tepat sekali")
	ErrRestockExceeds      = errors.New("returns: restock melebihi jumlah yang bisa dikembalikan")
	ErrRefundExceeds       = errors.New("returns: jumlah refund melebihi sisa yang bisa direfund")
	ErrRefundExists        = errors.New("returns: retur ini sudah punya refund")
)

type Service struct {
	Pool             *pgxpool.Pool
	Clock            func() time.Time
	Mailer           mail.Mailer // nil berarti tidak ada email
	ReturnWindowDays int
	CloudinaryCloud  string
	Refunds          *refund.Service
}

// NewService membuat Service; clock nil berarti time.Now.
func NewService(pool *pgxpool.Pool, clock func() time.Time, mailer mail.Mailer, windowDays int, cloud string, refunds *refund.Service) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{Pool: pool, Clock: clock, Mailer: mailer, ReturnWindowDays: windowDays, CloudinaryCloud: cloud, Refunds: refunds}
}

func invalid(field, msg string) *order.InputError {
	return &order.InputError{Code: "validation_error", Message: field + ": " + msg}
}

// cleanText memangkas spasi tepi dan menolak UTF-8 tidak valid atau NUL (Postgres menolaknya sebagai 500);
// panjang dihitung dalam karakter dan harus di antara min dan max.
func cleanText(field, v string, min, max int) (string, error) {
	v = strings.TrimSpace(v)
	if !utf8.ValidString(v) || strings.ContainsRune(v, 0) {
		return "", invalid(field, "mengandung karakter tidak valid")
	}
	if n := utf8.RuneCountInString(v); n < min || n > max {
		return "", invalid(field, "harus "+itoa(min)+" sampai "+itoa(max)+" karakter")
	}
	return v, nil
}
