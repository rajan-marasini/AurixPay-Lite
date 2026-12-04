package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/lmittmann/tint"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/app"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/database"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/search"
)

func main() {
	// Setting up logger with tinted handler
	slog.SetDefault(slog.New(tint.NewTextHandler(os.Stdout, nil)))

	// Loading environment variables
	if err := godotenv.Load(); err != nil {
		slog.Warn("Failed to load environment variables", "error", err.Error())
	}

	// Loading configuration
	cfg := config.Load()

	//Connect to a database
	db := database.ConnectPostgres(cfg)
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// Connect to Redis
	rdb := database.ConnectRedis(cfg)
	if rdb != nil {
		defer rdb.Close()
	}

	// Connect to OpenSearch and sync existing transactions
	searchClient := search.NewClient(cfg)
	search.SyncTransactionsFromDB(searchClient, db)

	// Creating new gin app
	app := app.NewGinApp(cfg, db, rdb, searchClient)

	// Starting server in a goroutine
	go func() {
		slog.Info("Server running on", "address", app.Server.Addr)
		if err := app.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server failed", "error", err.Error())
			os.Exit(1)
		}
	}()

	// Waiting for interrupt signal
	quitChan := make(chan os.Signal, 1)
	signal.Notify(quitChan, os.Interrupt, syscall.SIGTERM)

	// Handling graceful shutdown
	handleGracefulShutdown(app, quitChan)
}

func handleGracefulShutdown(app *app.AppWrapper, quitChan <-chan os.Signal) {
	<-quitChan

	slog.Info("Received signal, gracefully shutting down")

	if err := app.Close(); err != nil {
		slog.Error("Server forced to shutdown", "error", err.Error())
		os.Exit(1)
	}

	slog.Info("Server exited")
}
