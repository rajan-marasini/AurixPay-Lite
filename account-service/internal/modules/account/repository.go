package account

import (
	"context"
	"errors"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"gorm.io/gorm"
)

type Repository interface {
	FindByUserID(ctx context.Context, userID string) (*models.Account, error)
	FindRecentTransactions(ctx context.Context, accountID string, limit int) ([]models.Transaction, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindByUserID(ctx context.Context, userID string) (*models.Account, error) {
	var acc models.Account
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&acc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &acc, err
}

func (r *repository) FindRecentTransactions(ctx context.Context, accountID string, limit int) ([]models.Transaction, error) {
	var txs []models.Transaction
	err := r.db.WithContext(ctx).
		Where("sender_account_id = ?", accountID).
		Order("created_at DESC").
		Limit(limit).
		Find(&txs).Error
	return txs, err
}
