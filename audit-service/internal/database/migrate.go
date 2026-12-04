package database

import (
	"log/slog"
	"os"

	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.AuditLog{},
		&models.Notification{},
	)
	if err != nil {
		slog.Error("Failed to migrate audit-service tables", "error", err.Error())
		os.Exit(1)
	}

	slog.Info("Audit service migration completed")
}
