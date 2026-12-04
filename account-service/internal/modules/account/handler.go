package account

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
)

type Handler interface {
	GetDashboard(c *gin.Context)
}

type handler struct {
	serv Service
}

func NewHandler(serv Service) Handler {
	return &handler{serv: serv}
}

func (h *handler) GetDashboard(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	dashboard, err := h.serv.GetDashboard(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrAccountNotFound) {
			middleware.AbortWithHTTPError(c, http.StatusNotFound, err.Error(), err)
		} else {
			slog.Error("failed to fetch dashboard", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    dashboard,
	})
}
