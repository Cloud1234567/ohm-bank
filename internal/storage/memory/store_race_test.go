package memory_test

import (
	"context"
	"sync"
	"testing"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/money"
	"github.com/Cloud1234567/ohm-bank/internal/storage/memory"
)

func TestConcurrentMovesConserveMoney(t *testing.T) {
	ctx := context.Background()
	store := memory.NewStore()

	const start = money.Money(1_000_00) // 1,000.00 THB each
	store.Save(ctx, account.Account{ID: "a", Owner: "A", Balance: start})
	store.Save(ctx, account.Account{ID: "b", Owner: "B", Balance: start})

	const (
		workers = 100
		each    = 100
	)
	var wg sync.WaitGroup
	wg.Add(2 * workers)

	// Equal and opposite flows: a->b and b->a, same amount. Every transfer
	// is internal, so the TOTAL across both accounts must never change —
	// regardless of how the goroutines interleave. A correct store keeps
	// total == 2*start forever; lost updates make it drift.
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < each; j++ {
				store.Move(ctx, "a", "b", 1_00)
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < each; j++ {
				store.Move(ctx, "b", "a", 1_00)
			}
		}()
	}
	wg.Wait()

	a, _ := store.Get(ctx, "a")
	b, _ := store.Get(ctx, "b")
	total := a.Balance.Add(b.Balance)
	want := start.Add(start)
	if total != want {
		t.Fatalf("money was not conserved: total = %d, want %d (lost updates)", total, want)
	}
}
