package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/modules/audit"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/modules/notification"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB, cfg *config.Config) {
	api := r.Group("/api")
	v1 := api.Group("/v1")

	audit.RegisterAuditRoutes(v1.Group("/audit-logs"), db, cfg)
	notification.RegisterNotificationRoutes(v1.Group("/notifications"), db, cfg)
}
