package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
	"gorm.io/gorm"
)

func RegisterAuthRoute(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	handler := NewAuthHandler(NewAuthService(NewAuthRepository(db), cfg), cfg)

	router.POST("/register", handler.Register)
	router.POST("/login", handler.Login)

	router.POST("/logout", middleware.IsAuthenticated(cfg), handler.Logout)
	router.GET("/me", middleware.IsAuthenticated(cfg), handler.Me)
}
