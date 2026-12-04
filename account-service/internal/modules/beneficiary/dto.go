package beneficiary

import (
	"errors"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
)

var (
	ErrBeneficiaryNotFound      = errors.New("beneficiary not found")
	ErrBeneficiaryAlreadyExists = errors.New("beneficiary with this account number already exists")
	ErrSelfBeneficiary          = errors.New("cannot add your own account as a beneficiary")
)

type CreateBeneficiaryRequest struct {
	Name          string `json:"name" binding:"required,min=2,max=100"`
	AccountNumber string `json:"account_number" binding:"required,min=6,max=34"`
	BankName      string `json:"bank_name" binding:"required,min=2,max=100"`
}

type BeneficiaryResponse struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	AccountNumber string    `json:"account_number"`
	BankName      string    `json:"bank_name"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func toBeneficiaryResponse(b *models.Beneficiary) *BeneficiaryResponse {
	return &BeneficiaryResponse{
		ID:            b.ID,
		Name:          b.Name,
		AccountNumber: b.AccountNumber,
		BankName:      b.BankName,
		CreatedAt:     b.CreatedAt,
		UpdatedAt:     b.UpdatedAt,
	}
}
