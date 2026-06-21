package transfer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/money"
	"github.com/Cloud1234567/ohm-bank/internal/transfer"
)

type fakeRepo struct {
	called bool
	from   account.ID
	to     account.ID
	amount money.Money
	err    error
}

func (f *fakeRepo) Move(ctx context.Context, from, to account.ID, amount money.Money) error {
	f.called = true
	f.from = from
	f.to = to
	f.amount = amount
	return f.err
}

func TestTransferDelegatesToRepo(t *testing.T) {
	repo := &fakeRepo{}
	svc := transfer.NewService(repo)

	if err := svc.Transfer(context.Background(), "acc-1", "acc-2", 500); err != nil {
		t.Fatalf("Transfer failed: %v", err)
	}

	if !repo.called {
		t.Fatal("expected Move to be called")
	}

	if repo.from != "acc-1" || repo.to != "acc-2" || repo.amount != 500 {
		t.Errorf("Move got (%s, %s, %d), want (acc-1, acc-2, 500)", repo.from, repo.to, repo.amount)
	}
}

func TestTransferRejectSameAccount(t *testing.T) {
	repo := &fakeRepo{}
	svc := transfer.NewService(repo)

	err := svc.Transfer(context.Background(), "acc-1", "acc-1", 500)
	if !errors.Is(err, transfer.ErrSameAccount) {
		t.Fatalf("expected ErrSameAccount, got %v", err)
	}

	if repo.called {
		t.Error("Move should not be called when transferring to the same account")
	}
}

func TestTransferPropogateRepoError(t *testing.T) {
	repo := &fakeRepo{err: account.ErrInsufficientFunds}
	svc := transfer.NewService(repo)

	err := svc.Transfer(context.Background(), "acc-1", "acc-2", 500)
	if !errors.Is(err, account.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
}
