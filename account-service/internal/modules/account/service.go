package account

import (
	"context"
	"log/slog"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/cache"
	"github.com/redis/go-redis/v9"
)

const dashboardRecentLimit = 5

type Service interface {
	GetDashboard(ctx context.Context, userID string) (*DashboardResponse, error)
}

type service struct {
	repo Repository
	rdb  *redis.Client
}

func NewService(repo Repository, rdb *redis.Client) Service {
	return &service{repo: repo, rdb: rdb}
}

func (s *service) GetDashboard(ctx context.Context, userID string) (*DashboardResponse, error) {
	key := cache.DashboardKey(userID)
	var cached DashboardResponse
	if hit, err := cache.GetJSON(ctx, s.rdb, key, &cached); err != nil {
		slog.Warn("failed to read dashboard cache", "error", err)
	} else if hit {
		return &cached, nil
	}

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

	res := toDashboardResponse(acc, txs)
	if err := cache.SetJSON(ctx, s.rdb, key, res, cache.DashboardTTL); err != nil {
		slog.Warn("failed to write dashboard cache", "error", err)
	}

	return res, nil
}
