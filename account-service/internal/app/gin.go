package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/openapi"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/routes"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/search"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AppWrapper struct {
	*gin.Engine
	Server *http.Server
	Config *config.Config
}

func NewGinApp(cfg *config.Config, db *gorm.DB, rdb *redis.Client, searchClient *search.Client) *AppWrapper {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize a new gin engine
	r := gin.New()

	// Register middleware
	registerMiddleware(r, cfg)

	// Root route
	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Welcome to AurixPay-Lite/account-service API",
		})
	})

	// Health check route
	r.GET("/health", func(ctx *gin.Context) {
		if db != nil {
			sqlDB, err := db.DB()
			if err != nil || sqlDB.PingContext(ctx.Request.Context()) != nil {
				ctx.JSON(http.StatusServiceUnavailable, gin.H{
					"success": false,
					"status":  "unhealthy",
				})
				return
			}
		}

		redisStatus := "ok"
		if rdb == nil || rdb.Ping(ctx.Request.Context()).Err() != nil {
			redisStatus = "unavailable"
		}

		opensearchStatus := "ok"
		if searchClient == nil || searchClient.Ping(ctx.Request.Context()) != nil {
			opensearchStatus = "unavailable"
		}

		ctx.JSON(http.StatusOK, gin.H{
			"success":    true,
			"status":     "ok",
			"redis":      redisStatus,
			"opensearch": opensearchStatus,
		})
	})

	// Initialize the AppWrapper
	app := &AppWrapper{
		Engine: r,
		Config: cfg,
		Server: &http.Server{
			Addr:              fmt.Sprintf(":%s", cfg.PORT),
			Handler:           r,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}

	routes.RegisterRoutes(r, db, rdb, searchClient, cfg)
	openapi.RegisterDocsRoutes(r, !cfg.IsProduction())

	return app
}

func (w *AppWrapper) Run() error {
	return w.Server.ListenAndServe()
}

func (w *AppWrapper) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return w.Server.Shutdown(ctx)
}
