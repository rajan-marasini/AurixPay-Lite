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
		slog.Error("Failed to load environment variables", "error", err.Error())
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
