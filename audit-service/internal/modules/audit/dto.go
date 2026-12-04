package audit

import (
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/models"
)

type AuditLogResponse struct {
	ID              string    `json:"id"`
	EventType       string    `json:"event_type"`
	TransactionID   string    `json:"transaction_id"`
	ReferenceNumber string    `json:"reference_number"`
	ActorUserID     string    `json:"actor_user_id"`
	Amount          float64   `json:"amount"`
	Currency        string    `json:"currency"`
	Summary         string    `json:"summary"`
	CreatedAt       time.Time `json:"created_at"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type PaginatedAuditLogsResponse struct {
	Items      []*AuditLogResponse `json:"items"`
	Pagination PaginationMeta      `json:"pagination"`
}

func toAuditLogResponse(log *models.AuditLog) *AuditLogResponse {
	return &AuditLogResponse{
		ID:              log.ID,
		EventType:       log.EventType,
		TransactionID:   log.TransactionID,
		ReferenceNumber: log.ReferenceNumber,
		ActorUserID:     log.ActorUserID,
		Amount:          log.Amount,
		Currency:        log.Currency,
		Summary:         log.Summary,
		CreatedAt:       log.CreatedAt,
	}
}

func toPaginatedResponse(items []models.AuditLog, page, limit int, total int64) *PaginatedAuditLogsResponse {
	responses := make([]*AuditLogResponse, 0, len(items))
	for i := range items {
		responses = append(responses, toAuditLogResponse(&items[i]))
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	return &PaginatedAuditLogsResponse{
		Items: responses,
		Pagination: PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}
}
