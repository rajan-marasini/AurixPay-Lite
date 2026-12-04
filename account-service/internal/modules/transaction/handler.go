package transaction

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
)

type Handler interface {
	Transfer(c *gin.Context)
	ListCustomerTransactions(c *gin.Context)
	ListStaffTransactions(c *gin.Context)
	FlagTransaction(c *gin.Context)
	ApproveTransaction(c *gin.Context)
}

type handler struct {
	serv Service
}

func NewHandler(serv Service) Handler {
	return &handler{serv: serv}
}

func (h *handler) Transfer(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	var req CreateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	tx, err := h.serv.Transfer(c.Request.Context(), userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidAmount), errors.Is(err, ErrInvalidAmountPrecision), errors.Is(err, ErrSelfTransfer):
			middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		case errors.Is(err, ErrAccountNotFound), errors.Is(err, ErrBeneficiaryNotFound):
			middleware.AbortWithHTTPError(c, http.StatusNotFound, err.Error(), err)
		case errors.Is(err, ErrInsufficientBalance):
			middleware.AbortWithHTTPError(c, http.StatusUnprocessableEntity, err.Error(), err)
		default:
			slog.Error("failed to execute transfer", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "transfer completed successfully",
		"data":    tx,
	})
}

func (h *handler) ListCustomerTransactions(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	page, limit, err := parsePaginationParams(c)
	if err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	res, err := h.serv.ListCustomerTransactions(c.Request.Context(), userID, CustomerTransactionFilter{
		Page:  page,
		Limit: limit,
		Query: c.Query("q"),
	})
	if err != nil {
		if errors.Is(err, ErrAccountNotFound) {
			middleware.AbortWithHTTPError(c, http.StatusNotFound, err.Error(), err)
		} else {
			slog.Error("failed to list customer transactions", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    res,
	})
}

func (h *handler) ListStaffTransactions(c *gin.Context) {
	filter, err := parseStaffFilter(c)
	if err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	res, err := h.serv.ListStaffTransactions(c.Request.Context(), filter)
	if err != nil {
		if errors.Is(err, ErrInvalidFilter) {
			middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		} else {
			slog.Error("failed to list staff transactions", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    res,
	})
}

func (h *handler) FlagTransaction(c *gin.Context) {
	h.review(c, models.TransactionStatusFlagged)
}

func (h *handler) ApproveTransaction(c *gin.Context) {
	h.review(c, models.TransactionStatusApproved)
}

func (h *handler) review(c *gin.Context, status models.TransactionStatus) {
	staffUserID := c.GetString("user_id")
	if staffUserID == "" {
		middleware.AbortWithHTTPError(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	var uri struct {
		ID string `uri:"id" binding:"required,uuid"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		middleware.AbortWithHTTPError(c, http.StatusBadRequest, "invalid transaction id", err)
		return
	}

	updated, err := h.serv.ReviewTransaction(c.Request.Context(), staffUserID, uri.ID, status)
	if err != nil {
		switch {
		case errors.Is(err, ErrTransactionNotFound):
			middleware.AbortWithHTTPError(c, http.StatusNotFound, err.Error(), err)
		case errors.Is(err, ErrInvalidFilter):
			middleware.AbortWithHTTPError(c, http.StatusBadRequest, err.Error(), err)
		default:
			slog.Error("failed to update transaction status", "error", err)
			middleware.AbortWithHTTPError(c, http.StatusInternalServerError, "internal server error", err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "transaction status updated successfully",
		"data":    updated,
	})
}

func parsePaginationParams(c *gin.Context) (int, int, error) {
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

func parseStaffFilter(c *gin.Context) (StaffTransactionFilter, error) {
	page, limit, err := parsePaginationParams(c)
	if err != nil {
		return StaffTransactionFilter{}, err
	}

	filter := StaffTransactionFilter{
		Page:  page,
		Limit: limit,
	}

	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		st := models.TransactionStatus(strings.ToLower(raw))
		if !st.IsValid() {
			return StaffTransactionFilter{}, errors.New("status must be completed, flagged, or approved")
		}
		filter.Status = &st
	}

	if raw := strings.TrimSpace(c.Query("from")); raw != "" {
		t, err := parseDateQuery(raw, false)
		if err != nil {
			return StaffTransactionFilter{}, errors.New("invalid from date")
		}
		filter.From = &t
	}

	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		t, err := parseDateQuery(raw, true)
		if err != nil {
			return StaffTransactionFilter{}, errors.New("invalid to date")
		}
		filter.To = &t
	}

	if raw := strings.TrimSpace(c.Query("min_amount")); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || v < 0 {
			return StaffTransactionFilter{}, errors.New("min_amount must be a non-negative number")
		}
		filter.MinAmount = &v
	}

	if raw := strings.TrimSpace(c.Query("max_amount")); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || v < 0 {
			return StaffTransactionFilter{}, errors.New("max_amount must be a non-negative number")
		}
		filter.MaxAmount = &v
	}

	return filter, nil
}

func parseDateQuery(raw string, endOfDay bool) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, err
	}
	if endOfDay {
		return t.Add(24*time.Hour - time.Nanosecond).UTC(), nil
	}
	return t.UTC(), nil
}
