package memory

import (
	"context"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/money"
	"github.com/Cloud1234567/ohm-bank/internal/transfer"
)

type Store struct {
	cmds chan command
	done chan struct{}
}

type command interface{ command() }

func NewStore() *Store {
	s := &Store{cmds: make(chan command), done: make(chan struct{})}
	go s.run()
	return s
}

var (
	_ account.Repository  = (*Store)(nil)
	_ transfer.Repository = (*Store)(nil)
)

func (s *Store) run() {
	defer close(s.done)
	accounts := make(map[account.ID]account.Account)
	for c := range s.cmds {
		switch cmd := c.(type) {
		case getCmd:
			acc, ok := accounts[cmd.id]
			if !ok {
				cmd.reply <- getResult{err: account.ErrNotFound}
				continue
			}

			cmd.reply <- getResult{acc: acc}

		case saveCmd:
			accounts[cmd.acc.ID] = cmd.acc
			cmd.reply <- nil

		case moveCmd:
			cmd.reply <- move(accounts, cmd.from, cmd.to, cmd.amount)

		case addCmd:
			cmd.reply <- add(accounts, cmd.id, cmd.delta)
		}

	}

}

func move(accounts map[account.ID]account.Account, from, to account.ID, amount money.Money) error {
	src, ok := accounts[from]
	if !ok {
		return account.ErrNotFound
	}
	dst, ok := accounts[to]
	if !ok {
		return account.ErrNotFound
	}

	newSrc := src.Balance.Sub(amount)
	if newSrc.IsNegative() {
		return account.ErrInsufficientFunds
	}

	src.Balance = newSrc
	dst.Balance = dst.Balance.Add(amount)
	accounts[from] = src
	accounts[to] = dst
	return nil
}

func add(accounts map[account.ID]account.Account, id account.ID, delta money.Money) error {
	acc, ok := accounts[id]
	if !ok {
		return account.ErrNotFound
	}
	newBal := acc.Balance.Add(delta)
	if newBal.IsNegative() {
		return account.ErrInsufficientFunds
	}
	acc.Balance = newBal
	accounts[id] = acc
	return nil
}

type getResult struct {
	acc account.Account
	err error
}

type getCmd struct {
	id    account.ID
	reply chan getResult
}

type saveCmd struct {
	acc   account.Account
	reply chan error
}

type moveCmd struct {
	from, to account.ID
	amount   money.Money
	reply    chan error
}

type addCmd struct {
	id    account.ID
	delta money.Money
	reply chan error
}

func (getCmd) command()  {}
func (saveCmd) command() {}
func (moveCmd) command() {}
func (addCmd) command()  {}

func (s *Store) Get(ctx context.Context, id account.ID) (account.Account, error) {
	reply := make(chan getResult, 1)
	s.cmds <- getCmd{id: id, reply: reply}
	res := <-reply
	return res.acc, res.err
}

func (s *Store) Save(ctx context.Context, acc account.Account) error {
	reply := make(chan error, 1)
	s.cmds <- saveCmd{acc: acc, reply: reply}
	return <-reply
}

func (s *Store) Move(ctx context.Context, from, to account.ID, amount money.Money) error {
	reply := make(chan error, 1)
	s.cmds <- moveCmd{from: from, to: to, amount: amount, reply: reply}
	return <-reply
}

func (s *Store) AddBalance(ctx context.Context, id account.ID, delta money.Money) error {
	reply := make(chan error, 1)
	s.cmds <- addCmd{id: id, delta: delta, reply: reply}
	return <-reply
}

func (s *Store) Close() {
	close(s.cmds)
	<-s.done
}
