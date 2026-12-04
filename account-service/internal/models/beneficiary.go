package models

import "time"

type Beneficiary struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:uuidv7()" json:"id"`
	UserID        string    `gorm:"type:uuid;not null;uniqueIndex:idx_beneficiaries_user_account" json:"user_id"`
	User          User      `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	Name          string    `gorm:"type:varchar(100);not null" json:"name"`
	AccountNumber string    `gorm:"type:varchar(34);not null;uniqueIndex:idx_beneficiaries_user_account" json:"account_number"`
	BankName      string    `gorm:"type:varchar(100);not null" json:"bank_name"`
	CreatedAt     time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt     time.Time `gorm:"not null" json:"updated_at"`
}

func (Beneficiary) TableName() string {
	return "beneficiaries"
}
