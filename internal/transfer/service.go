package transfer

import (
	"context"
	"errors"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/money"
)

var ErrSameAccount = errors.New("transfer: source and destination must differ")

type Repository interface {
	Move(ctx context.Context, from, to account.ID, amount money.Money) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Transfer(ctx context.Context, from, to account.ID, amount money.Money) error {
	if amount.IsNegative() || amount.IsZero() {
		return account.ErrInvalidAmount
	}

	if from == to {
		return ErrSameAccount
	}

	return s.repo.Move(ctx, from, to, amount)
}
