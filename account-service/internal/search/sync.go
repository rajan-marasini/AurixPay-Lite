package search

import (
	"context"
	"log/slog"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"gorm.io/gorm"
)

func SyncTransactionsFromDB(osClient *Client, db *gorm.DB) {
	if osClient == nil || db == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := osClient.EnsureIndex(ctx); err != nil {
		slog.Warn("OpenSearch unavailable during index setup, search will fall back to PostgreSQL", "error", err.Error())
		return
	}

	var txs []models.Transaction
	if err := db.WithContext(ctx).Order("created_at ASC").Find(&txs).Error; err != nil {
		slog.Warn("Failed to read transactions for OpenSearch sync", "error", err.Error())
		return
	}

	if err := osClient.BulkIndexTransactions(ctx, txs); err != nil {
		slog.Warn("Failed to backfill transactions into OpenSearch", "error", err.Error())
		return
	}

	slog.Info("OpenSearch transaction index synced", "count", len(txs))
}
