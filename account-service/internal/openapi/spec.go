package openapi

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/middleware"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/modules/account"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/modules/auth"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/modules/beneficiary"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/modules/transaction"
	swopenapi "github.com/swaggest/openapi-go"
	"github.com/swaggest/openapi-go/openapi3"
)

type DataEnvelope[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data"`
}

type MessageEnvelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type HealthResponse struct {
	Success    bool   `json:"success"`
	Status     string `json:"status"`
	Redis      string `json:"redis,omitempty"`
	OpenSearch string `json:"opensearch,omitempty"`
}

type IDPathParam struct {
	ID string `path:"id" format:"uuid"`
}

type CustomerTxQuery struct {
	Page  int    `query:"page"`
	Limit int    `query:"limit"`
	Q     string `query:"q"`
}

type StaffTxQuery struct {
	Page      int     `query:"page"`
	Limit     int     `query:"limit"`
	Status    string  `query:"status"`
	From      string  `query:"from"`
	To        string  `query:"to"`
	MinAmount float64 `query:"min_amount"`
	MaxAmount float64 `query:"max_amount"`
}

type PaginationQuery struct {
	Page  int `query:"page"`
	Limit int `query:"limit"`
}

type AuditLogItem struct {
	ID              string    `json:"id"`
	EventType       string    `json:"event_type"`
	TransactionID   string    `json:"transaction_id"`
	ReferenceNumber string    `json:"reference_number"`
	ActorUserID     string    `json:"actor_user_id"`
	Amount          float64   `json:"amount"`
	Currency        string    `json:"currency"`
	Summary         string    `json:"summary"`
	CreatedAt       time.Time `json:"created_at"`
}

type PaginatedAuditLogs struct {
	Items      []AuditLogItem             `json:"items"`
	Pagination transaction.PaginationMeta `json:"pagination"`
}

type NotificationItem struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	TransactionID string    `json:"transaction_id"`
	Title         string    `json:"title"`
	Message       string    `json:"message"`
	IsRead        bool      `json:"is_read"`
	CreatedAt     time.Time `json:"created_at"`
}

type PaginatedNotifications struct {
	Items      []NotificationItem         `json:"items"`
	Pagination transaction.PaginationMeta `json:"pagination"`
}

type routeSpec struct {
	tag        string
	summary    string
	secured    bool
	req        []any
	successCode int
	resp       any
	errCodes   []int
}

var knownRouteSpecs = map[string]routeSpec{
	"GET /health": {
		tag:         "System",
		summary:     "Service health check",
		successCode: http.StatusOK,
		resp:        new(HealthResponse),
		errCodes:    []int{http.StatusServiceUnavailable},
	},
	"POST /api/v1/auth/register": {
		tag:         "Auth",
		summary:     "Register a new customer account",
		req:         []any{new(auth.RegisterRequest)},
		successCode: http.StatusCreated,
		resp:        new(DataEnvelope[auth.RegisterResponse]),
		errCodes:    []int{http.StatusBadRequest, http.StatusConflict},
	},
	"POST /api/v1/auth/login": {
		tag:         "Auth",
		summary:     "Authenticate user and issue JWT",
		req:         []any{new(auth.LoginRequest)},
		successCode: http.StatusOK,
		resp:        new(DataEnvelope[auth.LoginResponse]),
		errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests},
	},
	"POST /api/v1/auth/logout": {
		tag:         "Auth",
		summary:     "Clear session cookie and sign out",
		secured:     true,
		successCode: http.StatusOK,
		resp:        new(MessageEnvelope),
		errCodes:    []int{http.StatusUnauthorized},
	},
	"GET /api/v1/auth/me": {
		tag:         "Auth",
		summary:     "Get authenticated user profile",
		secured:     true,
		successCode: http.StatusOK,
		resp:        new(DataEnvelope[auth.ProfileResponse]),
		errCodes:    []int{http.StatusUnauthorized, http.StatusForbidden},
	},
	"GET /api/v1/dashboard": {
		tag:         "Customer - Account",
		summary:     "Get customer balance and last 5 transactions (Redis-cached)",
		secured:     true,
		successCode: http.StatusOK,
		resp:        new(DataEnvelope[account.DashboardResponse]),
		errCodes:    []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound},
	},
	"GET /api/v1/beneficiaries": {
		tag:         "Customer - Beneficiaries",
		summary:     "List saved beneficiaries",
		secured:     true,
		successCode: http.StatusOK,
		resp:        new(DataEnvelope[[]beneficiary.BeneficiaryResponse]),
		errCodes:    []int{http.StatusUnauthorized, http.StatusForbidden},
	},
	"POST /api/v1/beneficiaries": {
		tag:         "Customer - Beneficiaries",
		summary:     "Add a saved beneficiary",
		secured:     true,
		req:         []any{new(beneficiary.CreateBeneficiaryRequest)},
		successCode: http.StatusCreated,
		resp:        new(DataEnvelope[beneficiary.BeneficiaryResponse]),
		errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict},
	},
	"DELETE /api/v1/beneficiaries/{id}": {
		tag:         "Customer - Beneficiaries",
		summary:     "Delete an owned beneficiary",
		secured:     true,
		req:         []any{new(IDPathParam)},
		successCode: http.StatusOK,
		resp:        new(MessageEnvelope),
		errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound},
	},
	"POST /api/v1/transfers": {
		tag:         "Customer - Transactions",
		summary:     "Send money to a saved beneficiary",
		secured:     true,
		req:         []any{new(transaction.CreateTransferRequest)},
		successCode: http.StatusCreated,
		resp:        new(DataEnvelope[transaction.TransactionResponse]),
		errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	},
	"GET /api/v1/transactions": {
		tag:         "Customer - Transactions",
		summary:     "List and search customer transactions (OpenSearch-backed)",
		secured:     true,
		req:         []any{new(CustomerTxQuery)},
		successCode: http.StatusOK,
		resp:        new(DataEnvelope[transaction.PaginatedTransactionsResponse]),
		errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound},
	},
	"GET /api/v1/staff/transactions": {
		tag:         "Staff - Review",
		summary:     "Filter all transactions by status, date range, and amount range",
		secured:     true,
		req:         []any{new(StaffTxQuery)},
		successCode: http.StatusOK,
		resp:        new(DataEnvelope[transaction.PaginatedTransactionsResponse]),
		errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden},
	},
	"PATCH /api/v1/staff/transactions/{id}/flag": {
		tag:         "Staff - Review",
		summary:     "Flag a transaction for review",
		secured:     true,
		req:         []any{new(IDPathParam)},
		successCode: http.StatusOK,
		resp:        new(DataEnvelope[transaction.TransactionResponse]),
		errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound},
	},
	"PATCH /api/v1/staff/transactions/{id}/approve": {
		tag:         "Staff - Review",
		summary:     "Approve a transaction",
		secured:     true,
		req:         []any{new(IDPathParam)},
		successCode: http.StatusOK,
		resp:        new(DataEnvelope[transaction.TransactionResponse]),
		errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound},
	},
}

var auditServiceRoutes = []struct {
	method string
	path   string
	spec   routeSpec
}{
	{
		method: http.MethodGet,
		path:   "/api/v1/audit-logs",
		spec: routeSpec{
			tag:         "Staff - Audit Service",
			summary:     "List asynchronous transfer audit logs (audit-service)",
			secured:     true,
			req:         []any{new(PaginationQuery)},
			successCode: http.StatusOK,
			resp:        new(DataEnvelope[PaginatedAuditLogs]),
			errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden},
		},
	},
	{
		method: http.MethodGet,
		path:   "/api/v1/notifications",
		spec: routeSpec{
			tag:         "Customer - Notifications (Audit Service)",
			summary:     "List customer transfer notifications (audit-service)",
			secured:     true,
			req:         []any{new(PaginationQuery)},
			successCode: http.StatusOK,
			resp:        new(DataEnvelope[PaginatedNotifications]),
			errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden},
		},
	},
	{
		method: http.MethodPatch,
		path:   "/api/v1/notifications/{id}/read",
		spec: routeSpec{
			tag:         "Customer - Notifications (Audit Service)",
			summary:     "Mark a notification as read (audit-service)",
			secured:     true,
			req:         []any{new(IDPathParam)},
			successCode: http.StatusOK,
			resp:        new(MessageEnvelope),
			errCodes:    []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound},
		},
	},
}

// BuildSpec inspects registered Gin routes and reflects Go DTO structs into an OpenAPI 3.0.3 spec.
func BuildSpec(routes gin.RoutesInfo, useGatewayOrigin bool) (*openapi3.Spec, error) {
	reflector := openapi3.NewReflector()
	reflector.Spec.SetTitle("AurixPay Lite API")
	reflector.Spec.SetVersion("1.0.0")
	reflector.Spec.SetDescription(
		"REST API for AurixPay Lite (Account/Transaction Service & Audit/Notification Service). Generated automatically from Gin routes and Go DTO structs.",
	)
	reflector.Spec.WithServers(
		*(new(openapi3.Server).WithURL("/").WithDescription("Current origin")),
		*(new(openapi3.Server).WithURL("http://localhost:8000").WithDescription("Account service (local dev)")),
		*(new(openapi3.Server).WithURL("http://localhost:8001").WithDescription("Audit service (local dev)")),
		*(new(openapi3.Server).WithURL("https://localhost").WithDescription("HTTPS reverse proxy (Docker)")),
	)
	reflector.Spec.SetHTTPBearerTokenSecurity("BearerAuth", "JWT", "Bearer JWT issued by POST /api/v1/auth/login")

	for _, r := range routes {
		if r.Path == "/" || strings.HasPrefix(r.Path, "/openapi") || r.Path == "/docs" {
			continue
		}

		openAPIPath := ginPathToOpenAPI(r.Path)
		key := r.Method + " " + openAPIPath
		meta, known := knownRouteSpecs[key]
		if !known {
			meta = routeSpec{
				tag:         "API",
				summary:     r.Method + " " + openAPIPath,
				successCode: http.StatusOK,
				resp:        new(MessageEnvelope),
			}
		}

		if err := addOperation(reflector, r.Method, openAPIPath, meta); err != nil {
			return nil, err
		}
	}

	for _, ar := range auditServiceRoutes {
		if err := addOperation(reflector, ar.method, ar.path, ar.spec); err != nil {
			return nil, err
		}
		if !useGatewayOrigin {
			_ = reflector.Spec.SetupOperation(ar.method, ar.path, func(op *openapi3.Operation) error {
				op.WithServers(
					*(new(openapi3.Server).WithURL("http://localhost:8001").WithDescription("Audit service (local dev)")),
					*(new(openapi3.Server).WithURL("/").WithDescription("Current origin (reverse proxy)")),
				)
				return nil
			})
		}
	}

	return reflector.Spec, nil
}

func addOperation(reflector *openapi3.Reflector, method, path string, meta routeSpec) error {
	op, err := reflector.NewOperationContext(method, path)
	if err != nil {
		return err
	}

	op.SetTags(meta.tag)
	op.SetSummary(meta.summary)
	if meta.secured {
		op.AddSecurity("BearerAuth")
	}

	for _, reqStruct := range meta.req {
		op.AddReqStructure(reqStruct)
	}

	if meta.resp != nil {
		code := meta.successCode
		if code == 0 {
			code = http.StatusOK
		}
		op.AddRespStructure(meta.resp, swopenapi.WithHTTPStatus(code))
	}

	for _, errCode := range meta.errCodes {
		op.AddRespStructure(new(middleware.ErrorResponse), swopenapi.WithHTTPStatus(errCode))
	}

	return reflector.AddOperation(op)
}

func ginPathToOpenAPI(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, ":") {
			parts[i] = "{" + strings.TrimPrefix(part, ":") + "}"
		}
	}
	return strings.Join(parts, "/")
}

const swaggerHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>AurixPay Lite — API Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.ui = SwaggerUIBundle({
      url: '/openapi.json',
      dom_id: '#swagger-ui',
      deepLinking: true,
      persistAuthorization: true
    });
  </script>
</body>
</html>`

func RegisterDocsRoutes(r *gin.Engine, syncFiles bool) {
	spec, err := BuildSpec(r.Routes(), !syncFiles)
	if err != nil {
		slog.Warn("Failed to build OpenAPI spec", "error", err.Error())
		return
	}

	jsonBytes, err := spec.MarshalJSON()
	if err != nil {
		slog.Warn("Failed to marshal OpenAPI JSON", "error", err.Error())
		return
	}

	yamlBytes, err := spec.MarshalYAML()
	if err != nil {
		slog.Warn("Failed to marshal OpenAPI YAML", "error", err.Error())
		return
	}

	if syncFiles {
		writeSpecFiles(yamlBytes, jsonBytes)
	}

	r.GET("/openapi.json", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json; charset=utf-8", jsonBytes)
	})

	r.GET("/openapi.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml; charset=utf-8", yamlBytes)
	})

	r.GET("/docs", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerHTML))
	})
}

func writeSpecFiles(yamlBytes, jsonBytes []byte) {
	moduleRoot := findModuleRoot()
	if moduleRoot == "" {
		return
	}
	outDir := filepath.Join(filepath.Dir(moduleRoot), "docs")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(outDir, "openapi.yaml"), yamlBytes, 0o644)
	_ = os.WriteFile(filepath.Join(outDir, "openapi.json"), jsonBytes, 0o644)
}

func findModuleRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for range 5 {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}
