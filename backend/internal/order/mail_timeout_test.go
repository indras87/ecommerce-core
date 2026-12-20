package order

import (
	"context"
	"testing"
	"time"

	"ecommerce-core/backend/internal/mail"
)

type hangMailer struct{}

func (hangMailer) Send(ctx context.Context, _ mail.Message) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestSendMailTimesOutQuickly(t *testing.T) {
	s := &Service{Mailer: hangMailer{}}
	start := time.Now()
	s.sendMail(context.Background(), mail.Message{To: "a@x.id", Subject: "s"})
	if d := time.Since(start); d < 2*time.Second || d > 4*time.Second {
		t.Fatalf("sendMail harus menyerah sekitar 3 detik, ternyata %v", d)
	}
}
