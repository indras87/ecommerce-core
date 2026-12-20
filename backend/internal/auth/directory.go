package auth

import (
	"context"
	"errors"
	"time"
)

// User adalah pengguna di penyedia identitas (Clerk).
type User struct {
	ID, FirstName, LastName, Username, Email string
	CreatedAt                                time.Time
	Admin                                    bool
}

type CreateUser struct{ FirstName, LastName, Username, Email, Password string }

var ErrUserNotFound = errors.New("auth: user tidak ditemukan")

// RejectedError berarti penyedia identitas menolak permintaan (email atau username sudah dipakai, password
// lemah, dll.). Message aman ditampilkan ke admin.
type RejectedError struct{ Message string }

func (e *RejectedError) Error() string { return "auth: ditolak penyedia identitas: " + e.Message }

// Directory mengelola pengguna di penyedia identitas. Pemanggilan jaringan ke Clerk hanya lewat interface ini.
type Directory interface {
	List(ctx context.Context, limit, offset int) ([]User, int64, error)
	Get(ctx context.Context, id string) (User, error)
	Create(ctx context.Context, u CreateUser) (User, error)
	Delete(ctx context.Context, id string) error
}
