package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/modules/account"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/modules/auth"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/modules/beneficiary"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/modules/transaction"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/search"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client, searchClient *search.Client, cfg *config.Config) {
	api := r.Group("/api")
	v1 := api.Group("/v1")

	authGroup := v1.Group("/auth")
	auth.RegisterAuthRoute(authGroup, db, rdb, cfg)

	account.RegisterDashboardRoutes(v1.Group("/dashboard"), db, rdb, cfg)
	beneficiary.RegisterBeneficiaryRoutes(v1.Group("/beneficiaries"), db, cfg)
	transaction.RegisterCustomerRoutes(v1.Group("/transfers"), v1.Group("/transactions"), db, rdb, searchClient, cfg)
	transaction.RegisterStaffRoutes(v1.Group("/staff"), db, rdb, searchClient, cfg)
}
