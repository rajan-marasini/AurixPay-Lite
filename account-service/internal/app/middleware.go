package app

import (
	"github.com/gin-gonic/gin"
	middleware "github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
)

func registerMiddleware(r *gin.Engine) {
	r.Use(gin.Logger())
	r.Use(middleware.ErrorHandler())
	r.Use(gin.Recovery())
}
