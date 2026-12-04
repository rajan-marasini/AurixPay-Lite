package beneficiary

import (
	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"gorm.io/gorm"
)

func RegisterBeneficiaryRoutes(router *gin.RouterGroup, db *gorm.DB, cfg *config.Config) {
	h := NewHandler(NewService(NewRepository(db)))

	protected := router.Group("")
	protected.Use(middleware.IsAuthenticated(cfg), middleware.RequireRole(models.RoleCustomer))
	{
		protected.GET("", h.List)
		protected.POST("", h.Create)
		protected.DELETE("/:id", h.Delete)
	}
}
