package transaction

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	FindAccountByUserID(ctx context.Context, userID string) (*models.Account, error)
	FindUserIDByAccountID(ctx context.Context, accountID string) (string, error)
	FindBeneficiaryByIDAndUserID(ctx context.Context, beneficiaryID, userID string) (*models.Beneficiary, error)
	ExecuteTransfer(ctx context.Context, userID string, tx *models.Transaction) (string, error)
	ListCustomerTransactions(ctx context.Context, accountID string, filter CustomerTransactionFilter) ([]models.Transaction, int64, error)
	ListAllTransactions(ctx context.Context, filter StaffTransactionFilter) ([]models.Transaction, int64, error)
	UpdateTransactionStatus(ctx context.Context, txID string, status models.TransactionStatus, reviewerID string, reviewedAt time.Time) (*models.Transaction, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindAccountByUserID(ctx context.Context, userID string) (*models.Account, error) {
	var acc models.Account
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&acc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &acc, err
}

func (r *repository) FindUserIDByAccountID(ctx context.Context, accountID string) (string, error) {
	var acc models.Account
	err := r.db.WithContext(ctx).Select("user_id").Where("id = ?", accountID).First(&acc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return acc.UserID, err
}

func (r *repository) FindBeneficiaryByIDAndUserID(ctx context.Context, beneficiaryID, userID string) (*models.Beneficiary, error) {
	var b models.Beneficiary
	err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", beneficiaryID, userID).First(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &b, err
}

func (r *repository) ExecuteTransfer(ctx context.Context, userID string, txModel *models.Transaction) (string, error) {
	var recipientUserID string

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sender models.Account
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).First(&sender).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrAccountNotFound
		}
		if err != nil {
			return err
		}

		senderCents := math.Round(sender.Balance * 100)
		amountCents := math.Round(txModel.Amount * 100)
		if senderCents < amountCents {
			return ErrInsufficientBalance
		}

		newSenderBalance := (senderCents - amountCents) / 100
		if err := tx.Model(&sender).Update("balance", newSenderBalance).Error; err != nil {
			return err
		}

		// Credit recipient too if transferring to another AurixPay account.
		var recipient models.Account
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("account_number = ?", txModel.BeneficiaryAccountNumber).
			First(&recipient).Error
		if err == nil {
			newRecipientBalance := (math.Round(recipient.Balance*100) + amountCents) / 100
			if err := tx.Model(&recipient).Update("balance", newRecipientBalance).Error; err != nil {
				return err
			}
			recipientUserID = recipient.UserID
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		txModel.SenderAccountID = sender.ID
		txModel.Currency = sender.Currency
		return tx.Create(txModel).Error
	})

	return recipientUserID, err
}

func (r *repository) ListCustomerTransactions(ctx context.Context, accountID string, filter CustomerTransactionFilter) ([]models.Transaction, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Transaction{}).Where("sender_account_id = ?", accountID)

	if filter.Query != "" {
		like := "%" + strings.TrimSpace(filter.Query) + "%"
		query = query.Where(
			"(beneficiary_name ILIKE ? OR reference_number ILIKE ? OR CAST(amount AS TEXT) ILIKE ?)",
			like, like, like,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []models.Transaction
	offset := (filter.Page - 1) * filter.Limit
	if err := query.Order("created_at DESC").Limit(filter.Limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *repository) ListAllTransactions(ctx context.Context, filter StaffTransactionFilter) ([]models.Transaction, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Transaction{})

	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.From != nil {
		query = query.Where("created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("created_at <= ?", *filter.To)
	}
	if filter.MinAmount != nil {
		query = query.Where("amount >= ?", *filter.MinAmount)
	}
	if filter.MaxAmount != nil {
		query = query.Where("amount <= ?", *filter.MaxAmount)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []models.Transaction
	offset := (filter.Page - 1) * filter.Limit
	if err := query.Order("created_at DESC").Limit(filter.Limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *repository) UpdateTransactionStatus(ctx context.Context, txID string, status models.TransactionStatus, reviewerID string, reviewedAt time.Time) (*models.Transaction, error) {
	var tx models.Transaction
	err := r.db.WithContext(ctx).Where("id = ?", txID).First(&tx).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	err = r.db.WithContext(ctx).Model(&tx).Updates(map[string]any{
		"status":      status,
		"reviewed_by": reviewerID,
		"reviewed_at": reviewedAt,
	}).Error
	if err != nil {
		return nil, err
	}

	tx.Status = status
	tx.ReviewedBy = &reviewerID
	tx.ReviewedAt = &reviewedAt
	return &tx, nil
}
