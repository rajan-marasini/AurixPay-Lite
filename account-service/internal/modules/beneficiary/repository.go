package beneficiary

import (
	"context"
	"errors"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"gorm.io/gorm"
)

type Repository interface {
	ListByUserID(ctx context.Context, userID string) ([]models.Beneficiary, error)
	FindByUserAndAccountNumber(ctx context.Context, userID, accountNumber string) (*models.Beneficiary, error)
	FindUserAccountNumber(ctx context.Context, userID string) (string, error)
	Create(ctx context.Context, beneficiary *models.Beneficiary) error
	DeleteByIDAndUserID(ctx context.Context, id, userID string) (bool, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) ListByUserID(ctx context.Context, userID string) ([]models.Beneficiary, error) {
	var beneficiaries []models.Beneficiary
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&beneficiaries).Error
	return beneficiaries, err
}

func (r *repository) FindByUserAndAccountNumber(ctx context.Context, userID, accountNumber string) (*models.Beneficiary, error) {
	var b models.Beneficiary
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND account_number = ?", userID, accountNumber).
		First(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &b, err
}

func (r *repository) FindUserAccountNumber(ctx context.Context, userID string) (string, error) {
	var acc models.Account
	err := r.db.WithContext(ctx).
		Select("account_number").
		Where("user_id = ?", userID).
		First(&acc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return acc.AccountNumber, err
}

func (r *repository) Create(ctx context.Context, beneficiary *models.Beneficiary) error {
	return r.db.WithContext(ctx).Create(beneficiary).Error
}

func (r *repository) DeleteByIDAndUserID(ctx context.Context, id, userID string) (bool, error) {
	res := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&models.Beneficiary{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
