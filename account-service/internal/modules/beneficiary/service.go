package beneficiary

import (
	"context"
	"errors"
	"strings"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"gorm.io/gorm"
)

type Service interface {
	List(ctx context.Context, userID string) ([]*BeneficiaryResponse, error)
	Create(ctx context.Context, userID string, req *CreateBeneficiaryRequest) (*BeneficiaryResponse, error)
	Delete(ctx context.Context, userID, beneficiaryID string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) List(ctx context.Context, userID string) ([]*BeneficiaryResponse, error) {
	items, err := s.repo.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]*BeneficiaryResponse, 0, len(items))
	for i := range items {
		result = append(result, toBeneficiaryResponse(&items[i]))
	}
	return result, nil
}

func (s *service) Create(ctx context.Context, userID string, req *CreateBeneficiaryRequest) (*BeneficiaryResponse, error) {
	name := strings.TrimSpace(req.Name)
	accountNumber := strings.ToUpper(strings.TrimSpace(req.AccountNumber))
	bankName := strings.TrimSpace(req.BankName)

	ownAccountNumber, err := s.repo.FindUserAccountNumber(ctx, userID)
	if err != nil {
		return nil, err
	}
	if ownAccountNumber != "" && ownAccountNumber == accountNumber {
		return nil, ErrSelfBeneficiary
	}

	existing, err := s.repo.FindByUserAndAccountNumber(ctx, userID, accountNumber)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrBeneficiaryAlreadyExists
	}

	b := &models.Beneficiary{
		UserID:        userID,
		Name:          name,
		AccountNumber: accountNumber,
		BankName:      bankName,
	}
	if err := s.repo.Create(ctx, b); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrBeneficiaryAlreadyExists
		}
		return nil, err
	}

	return toBeneficiaryResponse(b), nil
}

func (s *service) Delete(ctx context.Context, userID, beneficiaryID string) error {
	deleted, err := s.repo.DeleteByIDAndUserID(ctx, beneficiaryID, userID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrBeneficiaryNotFound
	}
	return nil
}
