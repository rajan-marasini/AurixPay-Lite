package notification

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/middleware"
)

type Handler interface {
	List(c *gin.Context)
	MarkAsRead(c *gin.Context)
}

type handler struct {
	serv Service
}

func NewHandler(serv Service) Handler {
	return &handler{serv: serv}
}

func (h *handler) List(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	page, limit, err := parsePagination(c)
	if err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	res, err := h.serv.List(c.Request.Context(), userID, page, limit)
	if err != nil {
		slog.Error("failed to load notifications", "error", err)
		middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    res,
	})
}

func (h *handler) MarkAsRead(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	var uri struct {
		ID string `uri:"id" binding:"required,uuid"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, "invalid notification id", err)
		return
	}

	if err := h.serv.MarkAsRead(c.Request.Context(), userID, uri.ID); err != nil {
		if errors.Is(err, ErrNotificationNotFound) {
			middleware.AbortWithHTTPError(c, http.StatusNotFound, err.Error(), err)
		} else {
			slog.Error("failed to update notification", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "notification marked as read",
	})
}

func parsePagination(c *gin.Context) (int, int, error) {
	page := defaultPage
	limit := defaultLimit

	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return 0, 0, errors.New("page must be a positive integer")
		}
		page = v
	}

	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > maxLimit {
			return 0, 0, errors.New("limit must be between 1 and 100")
		}
		limit = v
	}

	return page, limit, nil
}
