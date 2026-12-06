package auth

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func RegisterAuthRoute(router *gin.RouterGroup, db *gorm.DB, rdb *redis.Client, cfg *config.Config) {
	handler := NewAuthHandler(NewAuthService(NewAuthRepository(db), cfg), cfg)

	router.POST("/register", middleware.RateLimit(rdb, "register", 10, time.Minute), handler.Register)
	router.POST("/login", middleware.RateLimit(rdb, "login", 10, time.Minute), handler.Login)

	router.POST("/logout", middleware.IsAuthenticated(cfg), handler.Logout)
	router.GET("/me", middleware.IsAuthenticated(cfg), handler.Me)
}
