package account

import (
	"context"

	"github.com/Cloud1234567/ohm-bank/internal/money"
)

type Repository interface {
	Get(ctx context.Context, id ID) (Account, error)
	Save(ctx context.Context, account Account) error
	AddBalance(ctx context.Context, id ID, delta money.Money) error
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
	return s.repo.AddBalance(ctx, id, amount)
}

func (s *Service) Withdraw(ctx context.Context, id ID, amount money.Money) error {
	if amount.IsNegative() || amount.IsZero() {
		return ErrInvalidAmount
	}
	return s.repo.AddBalance(ctx, id, -amount)
}
