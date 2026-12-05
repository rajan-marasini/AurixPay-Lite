package main

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/database"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Warn("Failed to load environment variables", "error", err.Error())
	}

	if len(os.Args) < 2 {
		slog.Error("Missing command argument (expected: migrate or seed)")
		os.Exit(1)
	}

	cfg := config.Load()

	db := database.ConnectPostgres(cfg)
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	command := os.Args[1]

	switch command {
	case "migrate":
		database.Migrate(db)
	case "seed":
		database.Seed(db)
	}
}
