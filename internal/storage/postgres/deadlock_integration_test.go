//go:build integration

package postgres_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/money"
	"github.com/Cloud1234567/ohm-bank/internal/storage/postgres"
	"github.com/Cloud1234567/ohm-bank/internal/transfer"
	"github.com/joho/godotenv"
)

func TestConcurrentTransfersDeadlock(t *testing.T) {
	_ = godotenv.Load("../../../.env")

	ctx := context.Background()
	db, err := postgres.Open(ctx)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10) // bound concurrency: gentle on the shared server, still plenty to deadlock

	store := postgres.NewStore(db)
	transfers := transfer.NewService(store)

	const (
		idA   = account.ID("deadlock-a")
		idB   = account.ID("deadlock-b")
		start = money.Money(1_000_000_00) // huge, so transfers never hit insufficient funds
	)
	if err := store.Save(ctx, account.Account{ID: idA, Owner: "A", Balance: start}); err != nil {
		t.Fatalf("seed A: %v", err)
	}
	if err := store.Save(ctx, account.Account{ID: idB, Owner: "B", Balance: start}); err != nil {
		t.Fatalf("seed B: %v", err)
	}

	const (
		workers = 10 // per direction → 20 goroutines colliding at once
		each    = 3  // tiny: a deadlock needs concurrency, not volume
	)

	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		deadlocks int
		others    int
	)
	record := func(err error) {
		if err == nil {
			return
		}
		mu.Lock()
		if strings.Contains(err.Error(), "deadlock detected") {
			deadlocks++
		} else {
			others++
		}
		mu.Unlock()
	}

	// Each transfer is bounded — a balance-changing txn must never block forever.
	doTransfer := func(from, to account.ID) {
		tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		record(transfers.Transfer(tctx, from, to, 1_00))
	}

	wg.Add(2 * workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < each; j++ {
				doTransfer(idA, idB) // A→B: locks A, then B
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < each; j++ {
				doTransfer(idB, idA) // B→A: locks B, then A
			}
		}()
	}
	wg.Wait()

	// Money is ALWAYS conserved — a deadlocked Move is rolled back whole (atomic).
	a, _ := store.Get(ctx, idA)
	b, _ := store.Get(ctx, idB)
	if got, want := a.Balance.Add(b.Balance), start.Add(start); got != want {
		t.Fatalf("money not conserved: %d, want %d", got, want)
	}

	t.Logf("deadlocks=%d others=%d", deadlocks, others)
	if deadlocks > 0 {
		t.Fatalf("DEADLOCKS: %d transfers aborted with 'deadlock detected' (others=%d) — Move locks rows in from→to order", deadlocks, others)
	}
}
