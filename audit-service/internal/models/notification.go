package models

import "time"

type Notification struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:uuidv7()" json:"id"`
	UserID        string    `gorm:"type:uuid;not null;uniqueIndex:idx_notif_user_tx;index:idx_notif_user_created,priority:1" json:"user_id"`
	TransactionID string    `gorm:"type:uuid;not null;uniqueIndex:idx_notif_user_tx" json:"transaction_id"`
	Title         string    `gorm:"type:varchar(120);not null" json:"title"`
	Message       string    `gorm:"type:varchar(255);not null" json:"message"`
	IsRead        bool      `gorm:"not null;default:false" json:"is_read"`
	CreatedAt     time.Time `gorm:"not null;index:idx_notif_user_created,priority:2,sort:desc" json:"created_at"`
}

func (Notification) TableName() string {
	return "notifications"
}
