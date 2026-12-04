package account

import "context"

const dashboardRecentLimit = 5

type Service interface {
	GetDashboard(ctx context.Context, userID string) (*DashboardResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetDashboard(ctx context.Context, userID string) (*DashboardResponse, error) {
	acc, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, ErrAccountNotFound
	}

	txs, err := s.repo.FindRecentTransactions(ctx, acc.ID, dashboardRecentLimit)
	if err != nil {
		return nil, err
	}

	return toDashboardResponse(acc, txs), nil
}
