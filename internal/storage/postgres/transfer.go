package postgres

import (
	"context"
	"fmt"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/money"
	"github.com/Cloud1234567/ohm-bank/internal/transfer"
	"github.com/uptrace/bun"
)

var _ transfer.Repository = (*Store)(nil)

func (s *Store) Move(ctx context.Context, from, to account.ID, amount money.Money) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {

		var locked []accountRow
		if err := tx.NewSelect().
			Model(&locked).
			Where("id IN (?)", bun.List([]string{string(from), string(to)})).
			Order("id").
			For("UPDATE").
			Scan(ctx); err != nil {
				return err
			}

		res, err := tx.NewUpdate().
			Model((*accountRow)(nil)).
			Set("balance = balance - ?", int64(amount)).
			Where("id = ?", string(from)).
			Where("balance >= ?", int64(amount)).
			Exec(ctx)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return s.classifyDebitFailure(ctx, tx, from)
		}

		res, err = tx.NewUpdate().
			Model((*accountRow)(nil)).
			Set("balance = balance + ?", int64(amount)).
			Where("id = ?", string(to)).
			Exec(ctx)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("transfer: destination %s, %w", to, account.ErrNotFound)
		}
		return nil

	})

}

func (s *Store) classifyDebitFailure(ctx context.Context, tx bun.Tx, id account.ID) error {
	exists, err := tx.NewSelect().
		Model((*accountRow)(nil)).
		Where("id = ?", string(id)).
		Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("transfer: source %s: %w", id, account.ErrNotFound)
	}
	return fmt.Errorf("transfer: source %s: %w", id, account.ErrInsufficientFunds)
}
