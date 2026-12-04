package models

import "time"

type Account struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:uuidv7()" json:"id"`
	UserID        string    `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	User          User      `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	AccountNumber string    `gorm:"type:varchar(20);not null;uniqueIndex" json:"account_number"`
	Balance       float64   `gorm:"type:numeric(18,2);not null;default:0;check:balance >= 0" json:"balance"`
	Currency      string    `gorm:"type:varchar(3);not null;default:'USD'" json:"currency"`
	CreatedAt     time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt     time.Time `gorm:"not null" json:"updated_at"`
}

func (Account) TableName() string {
	return "accounts"
}
