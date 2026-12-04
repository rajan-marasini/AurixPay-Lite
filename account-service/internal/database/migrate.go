package database

import (
	"log/slog"
	"os"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.User{},
		&models.Account{},
		&models.Beneficiary{},
		&models.Transaction{},
	)

	if err != nil {
		slog.Error("Failed to migrate database", "error", err.Error())
		os.Exit(1)
	}

	slog.Info("Database migration completed")

}
