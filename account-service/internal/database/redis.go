package database

import (
	"context"
	"log/slog"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/redis/go-redis/v9"
)

func ConnectRedis(cfg *config.Config) *redis.Client {
	opts, err := redis.ParseURL(cfg.REDIS_URL)
	if err != nil {
		slog.Warn("Invalid REDIS_URL, continuing without cache", "error", err.Error())
		return nil
	}

	rdb := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		slog.Warn("Failed to connect to Redis, continuing without cache", "error", err.Error())
		return rdb
	}

	slog.Info("Successfully connected to Redis")
	return rdb
}
