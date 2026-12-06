package transaction

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/utils"
)

type stubTransferService struct {
	transferFn func(ctx context.Context, userID string, req *CreateTransferRequest) (*TransactionResponse, error)
}

func (s *stubTransferService) Transfer(ctx context.Context, userID string, req *CreateTransferRequest) (*TransactionResponse, error) {
	return s.transferFn(ctx, userID, req)
}

func (s *stubTransferService) ListCustomerTransactions(_ context.Context, _ string, _ CustomerTransactionFilter) (*PaginatedTransactionsResponse, error) {
	return nil, nil
}

func (s *stubTransferService) ListStaffTransactions(_ context.Context, _ StaffTransactionFilter) (*PaginatedTransactionsResponse, error) {
	return nil, nil
}

func (s *stubTransferService) ReviewTransaction(_ context.Context, _, _ string, _ models.TransactionStatus) (*TransactionResponse, error) {
	return nil, nil
}

func setupTransferTestRouter(svc Service, cfg *config.Config) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ErrorHandler())

	h := NewHandler(svc)
	v1 := r.Group("/api/v1")
	v1.POST(
		"/transfers",
		middleware.IsAuthenticated(cfg),
		middleware.RequireRole(models.RoleCustomer),
		h.Transfer,
	)

	return r
}

func TestTransferHandler(t *testing.T) {
	cfg := &config.Config{JWT_SECRET: "unit-test-secret"}

	customerToken, err := utils.GenerateToken(&models.User{
		ID:    "01938f10-0000-7000-8000-000000000002",
		Email: "alice@aurixpay.local",
		Role:  models.RoleCustomer,
	}, cfg.JWT_SECRET)
	if err != nil {
		t.Fatalf("failed to generate customer token: %v", err)
	}

	svc := &stubTransferService{
		transferFn: func(_ context.Context, _ string, req *CreateTransferRequest) (*TransactionResponse, error) {
			if req.Amount > 1000 {
				return nil, ErrInsufficientBalance
			}
			return &TransactionResponse{
				ID:                       "01938f10-0000-7000-8300-000000000001",
				ReferenceNumber:          "AXP-20261206-ABCD1234",
				BeneficiaryName:          "Bob Martinez",
				BeneficiaryAccountNumber: "AXP100000002",
				Amount:                   req.Amount,
				Currency:                 "USD",
				Status:                   models.TransactionStatusCompleted,
			}, nil
		},
	}

	router := setupTransferTestRouter(svc, cfg)

	t.Run("201 created on valid transfer", func(t *testing.T) {
		body := bytes.NewBufferString(`{"beneficiary_id":"01938f10-0000-7000-8200-000000000001","amount":150.25,"description":"Rent"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/transfers", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+customerToken)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
		}

		var resp struct {
			Success bool                `json:"success"`
			Data    TransactionResponse `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if !resp.Success || resp.Data.ReferenceNumber != "AXP-20261206-ABCD1234" || resp.Data.Amount != 150.25 {
			t.Fatalf("unexpected response body: %+v", resp)
		}
	})

	t.Run("400 bad request on validation failure", func(t *testing.T) {
		body := bytes.NewBufferString(`{"beneficiary_id":"not-a-uuid","amount":-10}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/transfers", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+customerToken)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("401 unauthorized when JWT is missing or invalid", func(t *testing.T) {
		body := bytes.NewBufferString(`{"beneficiary_id":"01938f10-0000-7000-8200-000000000001","amount":50}`)

		missingReq := httptest.NewRequest(http.MethodPost, "/api/v1/transfers", body)
		missingReq.Header.Set("Content-Type", "application/json")
		missingRec := httptest.NewRecorder()
		router.ServeHTTP(missingRec, missingReq)
		if missingRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for missing JWT, got %d", missingRec.Code)
		}

		invalidReq := httptest.NewRequest(http.MethodPost, "/api/v1/transfers", bytes.NewBufferString(`{"beneficiary_id":"01938f10-0000-7000-8200-000000000001","amount":50}`))
		invalidReq.Header.Set("Content-Type", "application/json")
		invalidReq.Header.Set("Authorization", "Bearer invalid.jwt.token")
		invalidRec := httptest.NewRecorder()
		router.ServeHTTP(invalidRec, invalidReq)
		if invalidRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for invalid JWT, got %d", invalidRec.Code)
		}
	})

	t.Run("422 unprocessable entity on insufficient balance", func(t *testing.T) {
		body := bytes.NewBufferString(`{"beneficiary_id":"01938f10-0000-7000-8200-000000000001","amount":2500}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/transfers", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+customerToken)
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expected 422, got %d: %s", rec.Code, rec.Body.String())
		}
	})
}
