package notification

import "context"

const (
	defaultPage  = 1
	defaultLimit = 20
	maxLimit     = 100
)

type Service interface {
	List(ctx context.Context, userID string, page, limit int) (*PaginatedNotificationsResponse, error)
	MarkAsRead(ctx context.Context, userID, notificationID string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) List(ctx context.Context, userID string, page, limit int) (*PaginatedNotificationsResponse, error) {
	if page < 1 {
		page = defaultPage
	}
	if limit < 1 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	items, total, err := s.repo.ListByUserID(ctx, userID, page, limit)
	if err != nil {
		return nil, err
	}

	return toPaginatedResponse(items, page, limit, total), nil
}

func (s *service) MarkAsRead(ctx context.Context, userID, notificationID string) error {
	updated, err := s.repo.MarkAsRead(ctx, notificationID, userID)
	if err != nil {
		return err
	}
	if !updated {
		return ErrNotificationNotFound
	}
	return nil
}
