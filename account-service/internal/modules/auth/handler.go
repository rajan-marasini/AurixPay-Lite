package auth

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/utils"
)

type Handler interface {
	Register(c *gin.Context)
	Login(c *gin.Context)
	Logout(c *gin.Context)
	Me(c *gin.Context)
}

type handler struct {
	serv AuthService
	cfg  *config.Config
}

func NewAuthHandler(service AuthService, cfg *config.Config) Handler {
	return &handler{serv: service, cfg: cfg}
}

func (h *handler) Register(c *gin.Context) {
	var request RegisterRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	user, err := h.serv.Register(c.Request.Context(), &request)
	if err != nil {
		if errors.Is(err, ErrUserAlreadyExists) {
			middleware.AbortWithHTTPError(c, http.StatusConflict, "email is already registered", err)
		} else {
			slog.Error("failed to register user", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "user registered successfully", "data": user})
}

func (h *handler) Login(c *gin.Context) {
	var request LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	response, err := h.serv.Login(c.Request.Context(), &request)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "invalid email or password", err)
		case errors.Is(err, ErrAccountDisabled):
			middleware.AbortWithHTTPError(c, http.StatusForbidden, "account is disabled", err)
		default:
			slog.Error("failed to log in user", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	h.setAuthCookie(c, response.Token, int(utils.TokenTTL.Seconds()))

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "user logged in successfully",
		"data":    response,
	})
}

func (h *handler) Logout(c *gin.Context) {
	h.setAuthCookie(c, "", -1)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "user logged out successfully",
	})
}

func (h *handler) Me(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	profile, err := h.serv.GetProfile(c.Request.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "user not found", err)
		case errors.Is(err, ErrAccountDisabled):
			middleware.AbortWithHTTPError(c, http.StatusForbidden, "account is disabled", err)
		default:
			slog.Error("failed to fetch user profile", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    profile,
	})
}

func (h *handler) setAuthCookie(c *gin.Context, token string, maxAge int) {
	secure := h.cfg.IsProduction() || c.Request.TLS != nil
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("token", token, maxAge, "/", "", secure, true)
}
