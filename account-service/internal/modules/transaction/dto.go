package transaction

import (
	"errors"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
)

var (
	ErrAccountNotFound        = errors.New("account not found")
	ErrBeneficiaryNotFound    = errors.New("beneficiary not found")
	ErrTransactionNotFound    = errors.New("transaction not found")
	ErrInvalidAmount          = errors.New("amount must be greater than zero")
	ErrInvalidAmountPrecision = errors.New("amount must have at most two decimal places")
	ErrInsufficientBalance    = errors.New("insufficient account balance")
	ErrSelfTransfer           = errors.New("cannot transfer to your own account")
	ErrInvalidFilter          = errors.New("invalid filter parameters")
)

type CreateTransferRequest struct {
	BeneficiaryID string  `json:"beneficiary_id" binding:"required,uuid"`
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	Description   string  `json:"description" binding:"max=255"`
}

type TransactionResponse struct {
	ID                       string                   `json:"id"`
	ReferenceNumber          string                   `json:"reference_number"`
	SenderAccountID          string                   `json:"sender_account_id"`
	BeneficiaryID            *string                  `json:"beneficiary_id,omitempty"`
	BeneficiaryName          string                   `json:"beneficiary_name"`
	BeneficiaryAccountNumber string                   `json:"beneficiary_account_number"`
	Amount                   float64                  `json:"amount"`
	Currency                 string                   `json:"currency"`
	Description              string                   `json:"description,omitempty"`
	Status                   models.TransactionStatus `json:"status"`
	ReviewedBy               *string                  `json:"reviewed_by,omitempty"`
	ReviewedAt               *time.Time               `json:"reviewed_at,omitempty"`
	CreatedAt                time.Time                `json:"created_at"`
	UpdatedAt                time.Time                `json:"updated_at"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type PaginatedTransactionsResponse struct {
	Items      []*TransactionResponse `json:"items"`
	Pagination PaginationMeta         `json:"pagination"`
}

type CustomerTransactionFilter struct {
	Page  int
	Limit int
	Query string
}

type StaffTransactionFilter struct {
	Page      int
	Limit     int
	Status    *models.TransactionStatus
	From      *time.Time
	To        *time.Time
	MinAmount *float64
	MaxAmount *float64
}

func toTransactionResponse(tx *models.Transaction) *TransactionResponse {
	return &TransactionResponse{
		ID:                       tx.ID,
		ReferenceNumber:          tx.ReferenceNumber,
		SenderAccountID:          tx.SenderAccountID,
		BeneficiaryID:            tx.BeneficiaryID,
		BeneficiaryName:          tx.BeneficiaryName,
		BeneficiaryAccountNumber: tx.BeneficiaryAccountNumber,
		Amount:                   tx.Amount,
		Currency:                 tx.Currency,
		Description:              tx.Description,
		Status:                   tx.Status,
		ReviewedBy:               tx.ReviewedBy,
		ReviewedAt:               tx.ReviewedAt,
		CreatedAt:                tx.CreatedAt,
		UpdatedAt:                tx.UpdatedAt,
	}
}

func toPaginatedResponse(items []models.Transaction, page, limit int, total int64) *PaginatedTransactionsResponse {
	responses := make([]*TransactionResponse, 0, len(items))
	for i := range items {
		responses = append(responses, toTransactionResponse(&items[i]))
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	return &PaginatedTransactionsResponse{
		Items: responses,
		Pagination: PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}
}
