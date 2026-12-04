package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/server/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/server/internal/routes"
	"gorm.io/gorm"
)

type AppWrapper struct {
	*gin.Engine
	Server *http.Server
	Config *config.Config
}

func NewGinApp(cfg *config.Config, db *gorm.DB) *AppWrapper {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize a new gin engine
	r := gin.New()

	// Register middleware
	registerMiddleware(r)

	//Health check route
	r.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Welcome to AurixPay-Lite/server API",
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

	routes.RegisterRoutes(r, db, cfg)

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
