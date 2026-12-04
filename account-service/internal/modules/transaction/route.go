package transaction

import (
	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/events"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/search"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func RegisterCustomerRoutes(transfersGroup, transactionsGroup *gin.RouterGroup, db *gorm.DB, rdb *redis.Client, searchClient *search.Client, cfg *config.Config) {
	publisher := events.NewRedisStreamPublisher(rdb)
	h := NewHandler(NewService(NewRepository(db), rdb, publisher, searchClient))

	customerAuth := []gin.HandlerFunc{
		middleware.IsAuthenticated(cfg),
		middleware.RequireRole(models.RoleCustomer),
	}

	transfers := transfersGroup.Group("")
	transfers.Use(customerAuth...)
	{
		transfers.POST("", h.Transfer)
	}

	transactions := transactionsGroup.Group("")
	transactions.Use(customerAuth...)
	{
		transactions.GET("", h.ListCustomerTransactions)
	}
}

func RegisterStaffRoutes(staffGroup *gin.RouterGroup, db *gorm.DB, rdb *redis.Client, searchClient *search.Client, cfg *config.Config) {
	h := NewHandler(NewService(NewRepository(db), rdb, nil, searchClient))

	staff := staffGroup.Group("/transactions")
	staff.Use(middleware.IsAuthenticated(cfg), middleware.RequireRole(models.RoleStaff))
	{
		staff.GET("", h.ListStaffTransactions)
		staff.PATCH("/:id/flag", h.FlagTransaction)
		staff.PATCH("/:id/approve", h.ApproveTransaction)
	}
}
