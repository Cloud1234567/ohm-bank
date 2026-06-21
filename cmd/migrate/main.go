package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"

	"github.com/Cloud1234567/ohm-bank/internal/storage/postgres"
	"github.com/Cloud1234567/ohm-bank/migrations"
	"github.com/uptrace/bun/migrate"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on real environment variables")
	}
	ctx := context.Background()

	db, err := postgres.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 2. build the migrator from the discovered SQL files
	migrator := migrate.NewMigrator(db, migrations.Migrations)

	// 3. ensure Bun's bookkeeping tables exist (bun_migrations, bun_migration_locks)
	if err := migrator.Init(ctx); err != nil {
		log.Fatal(err)
	}

	// 4. dispatch on the subcommand: up | down | status
	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	switch cmd {
	case "up":
		group, err := migrator.Migrate(ctx)
		if err != nil {
			log.Fatal(err)
		}
		if group.IsZero() {
			fmt.Println("no new migrations to run (database is up to date)")
			return
		}
		fmt.Printf("migrated to %s\n", group)
	case "down":
		group, err := migrator.Rollback(ctx)
		if err != nil {
			log.Fatal(err)
		}
		if group.IsZero() {
			fmt.Println("no groups to roll back")
			return
		}
		fmt.Printf("rolled back %s\n", group)
	case "status":
		ms, err := migrator.MigrationsWithStatus(ctx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("all:       %s\n", ms)
		fmt.Printf("unapplied: %s\n", ms.Unapplied())
		fmt.Printf("last group: %s\n", ms.LastGroup())
	default:
		log.Fatalf("unknown command %q (use: up, down, status)", cmd)
	}
}
