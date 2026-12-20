package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/user"
)

type clerkDirectory struct{}

// NewClerkDirectory memakai kunci rahasia global SDK Clerk (diatur oleh NewClerkVerifier / clerk.SetKey).
func NewClerkDirectory() Directory { return clerkDirectory{} }

func fromClerk(u *clerk.User) User {
	out := User{ID: u.ID, CreatedAt: time.UnixMilli(u.CreatedAt).UTC()}
	if u.FirstName != nil {
		out.FirstName = *u.FirstName
	}
	if u.LastName != nil {
		out.LastName = *u.LastName
	}
	if u.Username != nil {
		out.Username = *u.Username
	}
	for _, e := range u.EmailAddresses {
		if e != nil && u.PrimaryEmailAddressID != nil && e.ID == *u.PrimaryEmailAddressID {
			out.Email = e.EmailAddress
		}
	}
	if out.Email == "" && len(u.EmailAddresses) > 0 && u.EmailAddresses[0] != nil {
		out.Email = u.EmailAddresses[0].EmailAddress
	}
	var meta struct {
		Role string `json:"role"`
	}
	_ = json.Unmarshal(u.PublicMetadata, &meta) // metadata kosong atau bukan objek: bukan admin
	out.Admin = meta.Role == "admin"
	return out
}

// mapErr menerjemahkan error API Clerk: 404 → ErrUserNotFound, 400/422 → RejectedError.
func mapErr(err error) error {
	var apiErr *clerk.APIErrorResponse
	if !errors.As(err, &apiErr) {
		return err
	}
	switch apiErr.HTTPStatusCode {
	case http.StatusNotFound:
		return ErrUserNotFound
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		msgs := make([]string, 0, len(apiErr.Errors))
		for _, e := range apiErr.Errors {
			if m := firstNonEmpty(e.LongMessage, e.Message); m != "" {
				msgs = append(msgs, m)
			}
		}
		return &RejectedError{Message: strings.Join(msgs, "; ")}
	}
	return err
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

func (clerkDirectory) List(ctx context.Context, limit, offset int) ([]User, int64, error) {
	params := &user.ListParams{OrderBy: clerk.String("-created_at")}
	params.Limit, params.Offset = clerk.Int64(int64(limit)), clerk.Int64(int64(offset))
	res, err := user.List(ctx, params)
	if err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]User, len(res.Users))
	for i, u := range res.Users {
		out[i] = fromClerk(u)
	}
	return out, res.TotalCount, nil
}

func (clerkDirectory) Get(ctx context.Context, id string) (User, error) {
	u, err := user.Get(ctx, id)
	if err != nil {
		return User{}, mapErr(err)
	}
	return fromClerk(u), nil
}

func (clerkDirectory) Create(ctx context.Context, c CreateUser) (User, error) {
	u, err := user.Create(ctx, &user.CreateParams{
		EmailAddresses: &[]string{c.Email}, Password: clerk.String(c.Password), Username: clerk.String(c.Username),
		FirstName: clerk.String(c.FirstName), LastName: clerk.String(c.LastName),
	})
	if err != nil {
		return User{}, mapErr(err)
	}
	return fromClerk(u), nil
}

func (clerkDirectory) Delete(ctx context.Context, id string) error {
	_, err := user.Delete(ctx, id)
	return mapErr(err)
}
