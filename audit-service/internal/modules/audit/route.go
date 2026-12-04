package audit

import (
	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/middleware"
	"gorm.io/gorm"
)

func RegisterAuditRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	h := NewHandler(NewService(NewRepository(db)))

	protected := router.Group("")
	protected.Use(middleware.IsAuthenticated(cfg), middleware.RequireRole("staff"))
	{
		protected.GET("", h.List)
	}
}
