package account

import (
	"context"

	"github.com/Cloud1234567/ohm-bank/internal/money"
)

type Repository interface {
	Get(ctx context.Context, id ID) (Account, error)
	Save(ctx context.Context, account Account) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Balance(ctx context.Context, id ID) (money.Money, error) {
	acc, err := s.repo.Get(ctx, id)
	if err != nil {
		return 0, err
	}
	return acc.Balance, nil
}

func (s *Service) Open(ctx context.Context, id ID, owner string) (Account, error) {
	acc := Account{
		ID:      id,
		Owner:   owner,
		Balance: 0,
	}
	if err := s.repo.Save(ctx, acc); err != nil {
		return Account{}, err
	}
	return acc, nil
}

func (s *Service) Deposit(ctx context.Context, id ID, amount money.Money) error {
	if amount.IsNegative() || amount.IsZero() {
		return ErrInvalidAmount
	}
	acc, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}

	acc.Balance = acc.Balance.Add(amount)
	return s.repo.Save(ctx, acc)
}

func (s *Service) Withdraw(ctx context.Context, id ID, amount money.Money) error {
	if amount.IsNegative() || amount.IsZero() {
		return ErrInvalidAmount
	}
	acc, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	newBalance := acc.Balance.Sub(amount)
	if newBalance.IsNegative() {
		return ErrInsufficientFunds
	}
	acc.Balance = newBalance
	return s.repo.Save(ctx, acc)
}
