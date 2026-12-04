package account

import (
	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/server/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/server/internal/middleware"
	"github.com/rajan-marasini/AurixPay-Lite/server/internal/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func RegisterDashboardRoutes(router *gin.RouterGroup, db *gorm.DB, rdb *redis.Client, cfg *config.Config) {
	h := NewHandler(NewService(NewRepository(db), rdb))

	protected := router.Group("")
	protected.Use(middleware.IsAuthenticated(cfg), middleware.RequireRole(models.RoleCustomer))
	{
		protected.GET("", h.GetDashboard)
	}
}
