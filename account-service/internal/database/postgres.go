package database

import (
	"log/slog"
	"os"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectPostgres(cfg *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DATABASE_URL), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Info),
		TranslateError: true,
	})

	if err != nil {
		slog.Error("Failed to connect to PostgreSQL", "error", err.Error())
		os.Exit(1)
	}

	slog.Info("Successfully connected to PostgreSQL")

	return db
}
