package app

import (
	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/middleware"
)

func registerMiddleware(r *gin.Engine) {
	r.Use(gin.Logger())
	r.Use(middleware.ErrorHandler())
	r.Use(gin.Recovery())
}
