package app

import (
	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
)

func registerMiddleware(r *gin.Engine, cfg *config.Config) {
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	if cfg.CORS_ALLOWED_ORIGINS != "" {
		r.Use(middleware.CORS(cfg.CORS_ALLOWED_ORIGINS))
	}
	r.Use(middleware.ErrorHandler())
}
