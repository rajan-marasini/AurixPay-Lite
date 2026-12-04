package notification

import (
	"errors"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/models"
)

var ErrNotificationNotFound = errors.New("notification not found")

type NotificationResponse struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	TransactionID string    `json:"transaction_id"`
	Title         string    `json:"title"`
	Message       string    `json:"message"`
	IsRead        bool      `json:"is_read"`
	CreatedAt     time.Time `json:"created_at"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type PaginatedNotificationsResponse struct {
	Items      []*NotificationResponse `json:"items"`
	Pagination PaginationMeta          `json:"pagination"`
}

func toNotificationResponse(n *models.Notification) *NotificationResponse {
	return &NotificationResponse{
		ID:            n.ID,
		UserID:        n.UserID,
		TransactionID: n.TransactionID,
		Title:         n.Title,
		Message:       n.Message,
		IsRead:        n.IsRead,
		CreatedAt:     n.CreatedAt,
	}
}

func toPaginatedResponse(items []models.Notification, page, limit int, total int64) *PaginatedNotificationsResponse {
	responses := make([]*NotificationResponse, 0, len(items))
	for i := range items {
		responses = append(responses, toNotificationResponse(&items[i]))
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	return &PaginatedNotificationsResponse{
		Items: responses,
		Pagination: PaginationMeta{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}
}
