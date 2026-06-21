package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/Cloud1234567/ohm-bank/internal/account"
	"github.com/Cloud1234567/ohm-bank/internal/storage/postgres"
	"github.com/Cloud1234567/ohm-bank/internal/transfer"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on real environment variables")
	}

	ctx := context.Background()
	db, err := postgres.Open(ctx)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("cannot reach database: %v", err)
	}

	log.Println("connected to Postgres")
	store := postgres.NewStore(db)
	accounts := account.NewService(store)
	transfers := transfer.NewService(store)

	const (
		ohm  = account.ID("acc-001")
		mali = account.ID("acc-002")
	)

	if _, err := accounts.Open(ctx, ohm, "Ohm"); err != nil {
		log.Fatalf("open %s: %v", ohm, err)
	}

	if _, err := accounts.Open(ctx, mali, "Mali"); err != nil {
		log.Fatalf("open %s: %v", mali, err)
	}

	if err := accounts.Deposit(ctx, ohm, 300_00); err != nil {
		log.Fatalf("deposit: %v", err)
	}

	fmt.Println("before transfer:")
	printBalances(ctx, accounts, ohm, mali)

	if err := transfers.Transfer(ctx, ohm, mali, 100_00); err != nil {
		log.Fatalf("transfer: %v", err)
	}
	fmt.Println("after transferring 100.00 THB Ohm -> Mali:")
	printBalances(ctx, accounts, ohm, mali)

	
	err = transfers.Transfer(ctx, mali, ohm, 999_00)
	switch {
	case errors.Is(err, account.ErrInsufficientFunds):
		fmt.Println("rejected as expected: insufficient funds (no money moved)")
	case err != nil:
		log.Fatalf("unexpected transfer error: %v", err)
	default:
		log.Fatal("expected the overdraft to be rejected, but it succeeded")
	}

}

func printBalances(ctx context.Context, svc *account.Service, ids ...account.ID) {
	for _, id := range ids {
		bal, err := svc.Balance(ctx, id)
		if err != nil {
			log.Fatalf("balance %s: %v", id, err)
		}
		fmt.Printf("  %s: %d satang\n", id, bal)
	}
}
