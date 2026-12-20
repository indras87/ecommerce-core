// Package mail berisi interface pengirim email, implementasi SMTP, fake untuk test dan template email.
package mail

import (
	"context"
	"log/slog"
	"sync"
)

type Message struct{ To, Subject, HTML string }

// Mailer mengirim satu email. Pemanggil mengirim setelah commit transaksi dan hanya me-log kegagalan.
type Mailer interface {
	Send(ctx context.Context, m Message) error
}

// Fake menampung email yang "terkirim"; aman dipakai bersamaan.
type Fake struct {
	mu   sync.Mutex
	Sent []Message
}

var _ Mailer = (*Fake)(nil)

func (f *Fake) Send(_ context.Context, m Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Sent = append(f.Sent, m)
	return nil
}

// Messages mengembalikan salinan email yang sudah terkirim.
func (f *Fake) Messages() []Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Message(nil), f.Sent...)
}

// SendBestEffort mengirim email setelah commit: batas 3 detik, tidak ikut batal bersama request,
// kegagalan hanya di-log. m nil berarti tidak ada email.
func SendBestEffort(ctx context.Context, m Mailer, msg Message) {
	if m == nil {
		return
	}
	mctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sendTimeout)
	defer cancel()
	if err := m.Send(mctx, msg); err != nil {
		slog.Error("kirim email gagal", "to", msg.To, "subject", msg.Subject, "error", err)
	}
}
