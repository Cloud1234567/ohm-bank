package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/money"
	"github.com/uptrace/bun"
)

type accountRow struct {
	bun.BaseModel `bun:"table:accounts"`

	ID      string `bun:"id,pk"`
	Owner   string `bun:"owner,notnull"`
	Balance int64  `bun:"balance,notnull"`
}

func toDomain(r accountRow) account.Account {
	return account.Account{
		ID:      account.ID(r.ID),
		Owner:   r.Owner,
		Balance: money.Money(r.Balance),
	}
}

func fromDomain(a account.Account) accountRow {
	return accountRow{
		ID:      string(a.ID),
		Owner:   a.Owner,
		Balance: int64(a.Balance),
	}
}

type Store struct {
	db *bun.DB
}

func NewStore(db *bun.DB) *Store {
	return &Store{db: db}
}

var _ account.Repository = (*Store)(nil)

func (s *Store) Get(ctx context.Context, id account.ID) (account.Account, error) {
	var row accountRow
	err := s.db.NewSelect().
		Model(&row).
		Where("id = ?", string(id)).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return account.Account{}, account.ErrNotFound
		}
		return account.Account{}, err
	}
	return toDomain(row), nil
}

func (s *Store) Save(ctx context.Context, acc account.Account) error {
	row := fromDomain(acc)
	_, err := s.db.NewInsert().
		Model(&row).
		On("CONFLICT (id) DO UPDATE").
		Set("owner = EXCLUDED.owner").
		Set("balance = EXCLUDED.balance").
		Exec(ctx)
	return err
}

func (s *Store) AddBalance(ctx context.Context, id account.ID, delta money.Money) error {
	res, err := s.db.NewUpdate().
		Model((*accountRow)(nil)).
		Set("balance = balance + ?", int64(delta)).
		Where("id = ?", string(id)).
		Where("balance + ? >= 0", int64(delta)).
		Exec(ctx)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return s.classifyBalanceFailure(ctx, id)
	}

	return nil

}

func (s *Store) classifyBalanceFailure(ctx context.Context, id account.ID) error {
	exists, err := s.db.NewSelect().
		Model((*accountRow)(nil)).
		Where("id = ?", string(id)).
		Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return account.ErrNotFound
	}
	return account.ErrInsufficientFunds
}
