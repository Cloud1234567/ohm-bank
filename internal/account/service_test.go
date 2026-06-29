package account_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/money"
)

type fakeRepo struct {
	data map[account.ID]account.Account
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		data: make(map[account.ID]account.Account),
	}
}

func (f *fakeRepo) Get(ctx context.Context, id account.ID) (account.Account, error) {
	a, ok := f.data[id]
	if !ok {
		return account.Account{}, account.ErrNotFound
	}
	return a, nil
}

func (f *fakeRepo) Save(ctx context.Context, acc account.Account) error {
	f.data[acc.ID] = acc
	return nil
}

func (f *fakeRepo) AddBalance(ctx context.Context, id account.ID, delta money.Money) error {
	a, ok := f.data[id]
	if !ok {
		return account.ErrNotFound
	}
	newBal := a.Balance.Add(delta)
	if newBal.IsNegative() {
		return account.ErrInsufficientFunds
	}
	a.Balance = newBal
	f.data[id] = a
	return nil
}

func TestDeposit(t *testing.T) {
	repo := newFakeRepo()
	repo.data["acc-1"] = account.Account{
		ID:      "acc-1",
		Balance: 100,
	}
	svc := account.NewService(repo)
	if err := svc.Deposit(context.Background(), "acc-1", 50); err != nil {
		t.Fatalf("Deposit failed: %v", err)
	}

	got, _ := svc.Balance(context.Background(), "acc-1")
	if got != 150 {
		t.Errorf("Balance after deposit = %d, want %d", got, 150)
	}
}

func TestWithdraw(t *testing.T) {
	repo := newFakeRepo()
	repo.data["acc-1"] = account.Account{
		ID:      "acc-1",
		Balance: 100,
	}
	svc := account.NewService(repo)
	if err := svc.Withdraw(context.Background(), "acc-1", 50); err != nil {
		t.Fatalf("Withdraw failed: %v", err)
	}

	got, _ := svc.Balance(context.Background(), "acc-1")
	if got != 50 {
		t.Errorf("Balance after withdrawal = %d, want %d", got, 50)
	}
}

func TestWithdrawInsufficientFunds(t *testing.T) {
	repo := newFakeRepo()
	repo.data["acc-1"] = account.Account{
		ID:      "acc-1",
		Balance: 100,
	}
	svc := account.NewService(repo)
	err := svc.Withdraw(context.Background(), "acc-1", 150)
	if !errors.Is(err, account.ErrInsufficientFunds) {
		t.Fatalf("Expected ErrInsufficientFunds, got %v", err)
	}
}

func TestDepositInvalidAmount(t *testing.T) {
	repo := newFakeRepo()
	repo.data["acc-1"] = account.Account{
		ID:      "acc-1",
		Balance: 100,
	}
	svc := account.NewService(repo)
	err := svc.Deposit(context.Background(), "acc-1", -50)
	if !errors.Is(err, account.ErrInvalidAmount) {
		t.Fatalf("Expected ErrInvalidAmount, got %v", err)
	}
}

func TestDepositUnknownAccount(t *testing.T) {
	repo := newFakeRepo()
	repo.data["acc-1"] = account.Account{
		ID:      "acc-1",
		Balance: 100,
	}
	svc := account.NewService(repo)
	err := svc.Deposit(context.Background(), "unknown-acc", 50)
	if !errors.Is(err, account.ErrNotFound) {
		t.Fatalf("Expected ErrNotFound, got %v", err)
	}
}

func TestExactBalanceWithdrawal(t *testing.T) {
	repo := newFakeRepo()
	repo.data["acc-1"] = account.Account{
		ID:      "acc-1",
		Balance: 100,
	}
	svc := account.NewService(repo)
	err := svc.Withdraw(context.Background(), "acc-1", 100)
	if err != nil {
		t.Fatalf("Withdraw failed: %v", err)
	}
}