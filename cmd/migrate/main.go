package main

import (
	"fmt"
	"os"

	"github.com/mohammadkze/gin-boilerplate/db"
	"github.com/mohammadkze/gin-boilerplate/internal/config"
	"github.com/mohammadkze/gin-boilerplate/internal/migrations"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load(".env")

	cfg := config.Load()

	dbConn, err := db.NewPostgres(cfg.Database)
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer dbConn.Close()

	migrator := migrations.NewMigrator(dbConn)
	migrator.Register(migrations.InitialMigration, migrations.SoftDeleteAuditMigration, migrations.AuditLogMigration)

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ./cmd/migrate/ [up|down|status]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "up":
		if err := migrator.Up(); err != nil {
			fmt.Printf("Migration failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Migrations applied successfully!")
	case "down":
		if err := migrator.Down(); err != nil {
			fmt.Printf("Rollback failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Migrations rolled back successfully!")
	case "status":
		if err := migrator.Status(); err != nil {
			fmt.Printf("Status check failed: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Println("Unknown command. Use: up, down, or status")
		os.Exit(1)
	}
}
