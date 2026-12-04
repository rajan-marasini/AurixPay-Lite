package beneficiary

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
)

type Handler interface {
	List(c *gin.Context)
	Create(c *gin.Context)
	Delete(c *gin.Context)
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

	beneficiaries, err := h.serv.List(c.Request.Context(), userID)
	if err != nil {
		slog.Error("failed to list beneficiaries", "error", err)
		middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    beneficiaries,
	})
}

func (h *handler) Create(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	var req CreateBeneficiaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	created, err := h.serv.Create(c.Request.Context(), userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrSelfBeneficiary):
			middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		case errors.Is(err, ErrBeneficiaryAlreadyExists):
			middleware.AbortWithHTTPError(c, http.StatusConflict, err.Error(), err)
		default:
			slog.Error("failed to create beneficiary", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "beneficiary added successfully",
		"data":    created,
	})
}

func (h *handler) Delete(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	var uri struct {
		ID string `uri:"id" binding:"required,uuid"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, "invalid beneficiary id", err)
		return
	}

	if err := h.serv.Delete(c.Request.Context(), userID, uri.ID); err != nil {
		if errors.Is(err, ErrBeneficiaryNotFound) {
			middleware.AbortWithHTTPError(c, http.StatusNotFound, err.Error(), err)
		} else {
			slog.Error("failed to delete beneficiary", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "beneficiary deleted successfully",
	})
}
