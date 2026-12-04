package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/lmittmann/tint"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/app"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/consumer"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/database"
)

func main() {
	slog.SetDefault(slog.New(tint.NewTextHandler(os.Stdout, nil)))

	if err := godotenv.Load(); err != nil {
		slog.Warn("Failed to load environment variables", "error", err.Error())
	}

	cfg := config.Load()

	db := database.ConnectPostgres(cfg)
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	rdb := database.ConnectRedis(cfg)
	defer rdb.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	streamConsumer := consumer.NewStreamConsumer(db, rdb)
	go streamConsumer.Start(ctx)

	httpApp := app.NewGinApp(cfg, db, rdb)
	go func() {
		slog.Info("Audit service running", "address", httpApp.Server.Addr)
		if err := httpApp.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Audit service failed", "error", err.Error())
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down audit service")
	cancel()

	if err := httpApp.Close(); err != nil {
		slog.Error("Audit service forced to shutdown", "error", err.Error())
		os.Exit(1)
	}
	slog.Info("Audit service exited")
}
