package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/utils"
)

func IsAuthenticated(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := extractToken(c)
		if !ok {
			c.Header("WWW-Authenticate", "Bearer")
			AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
			return
		}

		claims, err := utils.VerifyToken(tokenString, cfg.JWT_SECRET)
		if err != nil {
			c.Header("WWW-Authenticate", `Bearer error="invalid_token"`)
			AbortWithHTTPError(c, http.StatusUnauthorized, "invalid or expired token", err)
			return
		}

		c.Set("user", claims)
		c.Set("user_id", claims.Subject)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

func RequireRole(allowedRoles ...models.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("user_role")
		if !exists {
			AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
			return
		}

		role, ok := roleVal.(models.Role)
		if !ok {
			AbortWithHTTPError(c, http.StatusForbidden, "insufficient permissions", nil)
			return
		}

		for _, allowed := range allowedRoles {
			if role == allowed {
				c.Next()
				return
			}
		}

		AbortWithHTTPError(c, http.StatusForbidden, "insufficient permissions", nil)
	}
}

func extractToken(c *gin.Context) (string, bool) {
	if authHeader := c.GetHeader("Authorization"); authHeader != "" {
		parts := strings.Fields(authHeader)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") && parts[1] != "" {
			return parts[1], true
		}
		return "", false
	}

	token, err := c.Cookie("token")
	if err != nil || strings.TrimSpace(token) == "" {
		return "", false
	}
	return token, true
}
