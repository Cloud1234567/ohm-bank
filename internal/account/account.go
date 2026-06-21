package account

import (
	"errors"

	"github.com/Cloud1234567/ohm-bank/internal/money"
)

type ID string

type Account struct {
	ID      ID
	Owner   string
	Balance money.Money
}

var (
	ErrNotFound          = errors.New("account: not found")
	ErrInsufficientFunds = errors.New("account: insufficient funds")
	ErrInvalidAmount     = errors.New("account: amount must be positive")
)
