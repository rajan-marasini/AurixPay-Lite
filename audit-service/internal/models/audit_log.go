package models

import "time"

type AuditLog struct {
	ID              string    `gorm:"type:uuid;primaryKey;default:uuidv7()" json:"id"`
	EventType       string    `gorm:"type:varchar(50);not null;uniqueIndex:idx_audit_tx_event" json:"event_type"`
	TransactionID   string    `gorm:"type:uuid;not null;uniqueIndex:idx_audit_tx_event" json:"transaction_id"`
	ReferenceNumber string    `gorm:"type:varchar(40);not null;index" json:"reference_number"`
	ActorUserID     string    `gorm:"type:uuid;not null;index" json:"actor_user_id"`
	Amount          float64   `gorm:"type:numeric(18,2);not null" json:"amount"`
	Currency        string    `gorm:"type:varchar(3);not null" json:"currency"`
	Summary         string    `gorm:"type:varchar(255);not null" json:"summary"`
	CreatedAt       time.Time `gorm:"not null;index:idx_audit_created_at,sort:desc" json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}
