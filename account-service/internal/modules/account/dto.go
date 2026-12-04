package account

import (
	"errors"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
)

var ErrAccountNotFound = errors.New("account not found")

type AccountSummary struct {
	ID            string  `json:"id"`
	AccountNumber string  `json:"account_number"`
	Balance       float64 `json:"balance"`
	Currency      string  `json:"currency"`
}

type RecentTransaction struct {
	ID                       string                   `json:"id"`
	ReferenceNumber          string                   `json:"reference_number"`
	BeneficiaryID            *string                  `json:"beneficiary_id,omitempty"`
	BeneficiaryName          string                   `json:"beneficiary_name"`
	BeneficiaryAccountNumber string                   `json:"beneficiary_account_number"`
	Amount                   float64                  `json:"amount"`
	Currency                 string                   `json:"currency"`
	Description              string                   `json:"description,omitempty"`
	Status                   models.TransactionStatus `json:"status"`
	CreatedAt                time.Time                `json:"created_at"`
}

type DashboardResponse struct {
	Account            AccountSummary      `json:"account"`
	RecentTransactions []RecentTransaction `json:"recent_transactions"`
}

func toDashboardResponse(acc *models.Account, txs []models.Transaction) *DashboardResponse {
	recent := make([]RecentTransaction, 0, len(txs))
	for i := range txs {
		tx := txs[i]
		recent = append(recent, RecentTransaction{
			ID:                       tx.ID,
			ReferenceNumber:          tx.ReferenceNumber,
			BeneficiaryID:            tx.BeneficiaryID,
			BeneficiaryName:          tx.BeneficiaryName,
			BeneficiaryAccountNumber: tx.BeneficiaryAccountNumber,
			Amount:                   tx.Amount,
			Currency:                 tx.Currency,
			Description:              tx.Description,
			Status:                   tx.Status,
			CreatedAt:                tx.CreatedAt,
		})
	}

	return &DashboardResponse{
		Account: AccountSummary{
			ID:            acc.ID,
			AccountNumber: acc.AccountNumber,
			Balance:       acc.Balance,
			Currency:      acc.Currency,
		},
		RecentTransactions: recent,
	}
}
