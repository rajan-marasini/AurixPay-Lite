package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/config"
)

type tokenClaims struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}

func IsAuthenticated(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, ok := extractToken(c)
		if !ok {
			c.Header("WWW-Authenticate", "Bearer")
			AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
			return
		}

		claims, err := verifyToken(tokenString, cfg.JWT_SECRET)
		if err != nil {
			c.Header("WWW-Authenticate", `Bearer error="invalid_token"`)
			AbortWithHTTPError(c, http.StatusUnauthorized, "invalid or expired token", err)
			return
		}

		c.Set("user_id", claims.Subject)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("user_role")
		if role == "" {
			AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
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

func verifyToken(tokenString, secret string) (*tokenClaims, error) {
	if secret == "" {
		return nil, errors.New("jwt secret is empty")
	}

	token, err := jwt.ParseWithClaims(
		tokenString,
		&tokenClaims{},
		func(_ *jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*tokenClaims)
	if !ok || !token.Valid || claims.Subject == "" {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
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
