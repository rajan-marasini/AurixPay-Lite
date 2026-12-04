package models

import "time"

type TransactionStatus string

const (
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFlagged   TransactionStatus = "flagged"
	TransactionStatusApproved  TransactionStatus = "approved"
)

func (s TransactionStatus) IsValid() bool {
	return s == TransactionStatusCompleted || s == TransactionStatusFlagged || s == TransactionStatusApproved
}

type Transaction struct {
	ID                       string            `gorm:"type:uuid;primaryKey;default:uuidv7()" json:"id"`
	ReferenceNumber          string            `gorm:"type:varchar(40);not null;uniqueIndex" json:"reference_number"`
	SenderAccountID          string            `gorm:"type:uuid;not null;index:idx_transactions_sender_created,priority:1" json:"sender_account_id"`
	SenderAccount            Account           `gorm:"foreignKey:SenderAccountID;references:ID;constraint:OnDelete:RESTRICT" json:"-"`
	BeneficiaryID            *string           `gorm:"type:uuid;index" json:"beneficiary_id,omitempty"`
	Beneficiary              *Beneficiary      `gorm:"foreignKey:BeneficiaryID;references:ID;constraint:OnDelete:SET NULL" json:"-"`
	BeneficiaryName          string            `gorm:"type:varchar(100);not null" json:"beneficiary_name"`
	BeneficiaryAccountNumber string            `gorm:"type:varchar(34);not null" json:"beneficiary_account_number"`
	Amount                   float64           `gorm:"type:numeric(18,2);not null;check:amount > 0;index:idx_transactions_amount" json:"amount"`
	Currency                 string            `gorm:"type:varchar(3);not null;default:'USD'" json:"currency"`
	Description              string            `gorm:"type:varchar(255)" json:"description,omitempty"`
	Status                   TransactionStatus `gorm:"type:varchar(20);not null;default:'completed';check:status IN ('completed','flagged','approved');index:idx_transactions_status_created,priority:1" json:"status"`
	ReviewedBy               *string           `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	Reviewer                 *User             `gorm:"foreignKey:ReviewedBy;references:ID;constraint:OnDelete:SET NULL" json:"-"`
	ReviewedAt               *time.Time        `json:"reviewed_at,omitempty"`
	CreatedAt                time.Time         `gorm:"not null;index:idx_transactions_sender_created,priority:2,sort:desc;index:idx_transactions_status_created,priority:2,sort:desc;index:idx_transactions_created_at,sort:desc" json:"created_at"`
	UpdatedAt                time.Time         `gorm:"not null" json:"updated_at"`
}

func (Transaction) TableName() string {
	return "transactions"
}
