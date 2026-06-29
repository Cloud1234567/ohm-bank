//go:build integration

package postgres_test

import (
	"context"
	"sync"
	"testing"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/money"
	"github.com/Cloud1234567/ohm-bank/internal/storage/postgres"
	"github.com/joho/godotenv"
)

func TestDepositLostUpdate(t *testing.T) {
	_ = godotenv.Load("../../../.env") // pull DB_PASSWORD from the repo-root .env

	ctx := context.Background()
	db, err := postgres.Open(ctx)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	store := postgres.NewStore(db)
	accounts := account.NewService(store)

	// Isolated test row in ohmbank; Open() upserts it back to balance 0,
	// so the test is idempotent and touches nothing else.
	const id = account.ID("lostupdate-test")
	if _, err := accounts.Open(ctx, id, "LostUpdate"); err != nil {
		t.Fatalf("open account: %v", err)
	}

	const (
		workers = 100
		amount  = money.Money(1_00) // 1.00 THB each
	)

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			if err := accounts.Deposit(ctx, id, amount); err != nil {
				t.Errorf("deposit: %v", err) // Errorf (not Fatalf) is goroutine-safe
			}
		}()
	}
	wg.Wait()

	got, err := accounts.Balance(ctx, id)
	if err != nil {
		t.Fatalf("balance: %v", err)
	}
	want := money.Money(workers) * amount // 100 × 1.00 = 100.00 THB = 10000 satang
	if got != want {
		t.Fatalf("LOST UPDATES: balance = %d satang, want %d — Deposit's Get→Save is not atomic", got, want)
	}
}
