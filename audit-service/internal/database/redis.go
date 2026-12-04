package database

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/config"
	"github.com/redis/go-redis/v9"
)

func ConnectRedis(cfg *config.Config) *redis.Client {
	opts, err := redis.ParseURL(cfg.REDIS_URL)
	if err != nil {
		slog.Error("Invalid REDIS_URL", "error", err.Error())
		os.Exit(1)
	}

	rdb := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		slog.Warn("Redis ping failed on startup", "error", err.Error())
	} else {
		slog.Info("Successfully connected to Redis")
	}

	return rdb
}
