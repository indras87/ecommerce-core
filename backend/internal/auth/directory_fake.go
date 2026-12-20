package auth

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

// FakeDirectory adalah Directory in-memory untuk test. Aman dipakai bersamaan.
type FakeDirectory struct {
	mu    sync.Mutex
	users map[string]User
	n     int
	// Now menentukan CreatedAt; nil berarti time.Now.
	Now func() time.Time
	// CreateErr, bila diisi, dikembalikan oleh Create (misalnya *RejectedError).
	CreateErr error
}

var _ Directory = (*FakeDirectory)(nil)

// Add menyisipkan user (ID otomatis bila kosong) dan mengembalikannya.
func (f *FakeDirectory) Add(u User) User {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.add(u)
}

func (f *FakeDirectory) add(u User) User {
	if f.users == nil {
		f.users = map[string]User{}
	}
	f.n++
	if u.ID == "" {
		u.ID = fmt.Sprintf("user_fake%d", f.n)
	}
	if u.CreatedAt.IsZero() {
		now := time.Now
		if f.Now != nil {
			now = f.Now
		}
		u.CreatedAt = now().Add(time.Duration(f.n) * time.Second).UTC()
	}
	f.users[u.ID] = u
	return u
}

func (f *FakeDirectory) List(_ context.Context, limit, offset int) ([]User, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	all := make([]User, 0, len(f.users))
	for _, u := range f.users {
		all = append(all, u)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) }) // terbaru dulu
	total := int64(len(all))
	if offset >= len(all) {
		return []User{}, total, nil
	}
	return all[offset:min(offset+limit, len(all))], total, nil
}

func (f *FakeDirectory) Get(_ context.Context, id string) (User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u, ok := f.users[id]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return u, nil
}

func (f *FakeDirectory) Create(_ context.Context, c CreateUser) (User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.CreateErr != nil {
		return User{}, f.CreateErr
	}
	for _, u := range f.users {
		if u.Email == c.Email || u.Username == c.Username {
			return User{}, &RejectedError{Message: "email atau username sudah dipakai"}
		}
	}
	return f.add(User{FirstName: c.FirstName, LastName: c.LastName, Username: c.Username, Email: c.Email}), nil
}

func (f *FakeDirectory) Delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.users[id]; !ok {
		return ErrUserNotFound
	}
	delete(f.users, id)
	return nil
}
