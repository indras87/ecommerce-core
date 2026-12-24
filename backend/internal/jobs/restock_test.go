package jobs_test

import (
	"context"
	"testing"
	"time"

	"ecommerce-core/backend/internal/jobs"
	"ecommerce-core/backend/internal/mail"
	"ecommerce-core/backend/internal/testutil"
)

func TestRestockStartRunsUntilCancelled(t *testing.T) {
	pool := testutil.NewDB(t)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 2})
	if _, err := pool.Exec(t.Context(), `INSERT INTO stock_alerts (variant_id, user_id, email) VALUES ($1, 'u1', 'a@x.id')`, v); err != nil {
		t.Fatal(err)
	}
	m := &mail.Fake{}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		(&jobs.Restock{Pool: pool, Mailer: m, StoreURL: "http://toko.test", Clock: time.Now}).Start(ctx, 10*time.Millisecond)
	}()
	for start := time.Now(); len(m.Messages()) == 0 && time.Since(start) < 5*time.Second; {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	if len(m.Messages()) != 1 {
		t.Errorf("email: %d", len(m.Messages()))
	}
}
