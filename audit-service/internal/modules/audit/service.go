package audit

import "context"

const (
	defaultPage  = 1
	defaultLimit = 20
	maxLimit     = 100
)

type Service interface {
	List(ctx context.Context, page, limit int) (*PaginatedAuditLogsResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) List(ctx context.Context, page, limit int) (*PaginatedAuditLogsResponse, error) {
	if page < 1 {
		page = defaultPage
	}
	if limit < 1 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	items, total, err := s.repo.List(ctx, page, limit)
	if err != nil {
		return nil, err
	}

	return toPaginatedResponse(items, page, limit, total), nil
}
