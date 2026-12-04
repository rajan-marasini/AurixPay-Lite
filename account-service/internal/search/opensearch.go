package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/config"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
)

const TransactionsIndex = "transactions"

type Client struct {
	baseURL  string
	username string
	password string
	http     *http.Client
}

type transactionDoc struct {
	ID                       string                   `json:"id"`
	ReferenceNumber          string                   `json:"reference_number"`
	SenderAccountID          string                   `json:"sender_account_id"`
	BeneficiaryID            *string                  `json:"beneficiary_id,omitempty"`
	BeneficiaryName          string                   `json:"beneficiary_name"`
	BeneficiaryAccountNumber string                   `json:"beneficiary_account_number"`
	Amount                   float64                  `json:"amount"`
	AmountText               string                   `json:"amount_text"`
	Currency                 string                   `json:"currency"`
	Description              string                   `json:"description,omitempty"`
	Status                   models.TransactionStatus `json:"status"`
	ReviewedBy               *string                  `json:"reviewed_by,omitempty"`
	ReviewedAt               *time.Time               `json:"reviewed_at,omitempty"`
	CreatedAt                time.Time                `json:"created_at"`
	UpdatedAt                time.Time                `json:"updated_at"`
}

func NewClient(cfg *config.Config) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.OPENSEARCH_URL), "/")
	if baseURL == "" {
		return nil
	}
	return &Client{
		baseURL:  baseURL,
		username: cfg.OPENSEARCH_USERNAME,
		password: cfg.OPENSEARCH_PASSWORD,
		http:     &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *Client) Ping(ctx context.Context) error {
	if c == nil {
		return fmt.Errorf("opensearch client is nil")
	}
	status, body, err := c.doJSON(ctx, http.MethodGet, "/", nil)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("opensearch ping failed (%d): %s", status, string(body))
	}
	return nil
}

func (c *Client) EnsureIndex(ctx context.Context) error {
	if c == nil {
		return nil
	}

	mapping := json.RawMessage(`{
		"mappings": {
			"properties": {
				"sender_account_id": { 
					"type": "keyword" 
				},
				"beneficiary_name": { 
					"type": "text" 
				},
				"reference_number": { 
					"type": "text", 
					"fields": { 
						"keyword": { 
							"type": "keyword" 
							} 
						} 
					},
				"amount_text": { 
					"type": "text", 
					"fields": { 
						"keyword": { 
							"type": "keyword" 
							} 
						} 
					},
				"amount": { 
					"type": "double" 
				},
				"created_at": { 
					"type": "date"
				}
			}
		}
	}`)

	status, body, err := c.doJSON(ctx, http.MethodPut, "/"+TransactionsIndex, mapping)
	if err != nil {
		return err
	}
	if status == http.StatusBadRequest && strings.Contains(string(body), "resource_already_exists_exception") {
		return nil
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("failed to create opensearch index (%d): %s", status, string(body))
	}
	return nil
}

func (c *Client) IndexTransaction(ctx context.Context, tx *models.Transaction) error {
	if c == nil || tx == nil {
		return nil
	}

	doc := toDoc(tx)
	path := fmt.Sprintf("/%s/_doc/%s?refresh=wait_for", TransactionsIndex, tx.ID)
	status, body, err := c.doJSON(ctx, http.MethodPut, path, doc)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("failed to index transaction (%d): %s", status, string(body))
	}
	return nil
}

func (c *Client) BulkIndexTransactions(ctx context.Context, txs []models.Transaction) error {
	if c == nil || len(txs) == 0 {
		return nil
	}

	var buf bytes.Buffer
	for i := range txs {
		meta, err := json.Marshal(map[string]any{
			"index": map[string]any{
				"_index": TransactionsIndex,
				"_id":    txs[i].ID,
			},
		})
		if err != nil {
			return err
		}
		doc, err := json.Marshal(toDoc(&txs[i]))
		if err != nil {
			return err
		}
		buf.Write(meta)
		buf.WriteByte('\n')
		buf.Write(doc)
		buf.WriteByte('\n')
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/_bulk?refresh=true", &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-ndjson")
	if c.username != "" {
		req.SetBasicAuth(c.username, c.password)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("bulk index failed (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}

func (c *Client) SearchCustomerTransactions(ctx context.Context, senderAccountID, query string, page, limit int) ([]models.Transaction, int64, error) {
	should := []map[string]any{
		{
			"multi_match": map[string]any{
				"query":  query,
				"type":   "phrase_prefix",
				"fields": []string{"beneficiary_name", "reference_number", "amount_text"},
			},
		},
		{
			"wildcard": map[string]any{
				"reference_number.keyword": map[string]any{
					"value":            "*" + strings.ToUpper(query) + "*",
					"case_insensitive": true,
				},
			},
		},
		{
			"wildcard": map[string]any{
				"amount_text.keyword": map[string]any{
					"value": "*" + query + "*",
				},
			},
		},
	}

	if amt, err := strconv.ParseFloat(query, 64); err == nil {
		should = append(should, map[string]any{
			"term": map[string]any{"amount": amt},
		})
	}

	payload := map[string]any{
		"from":             (page - 1) * limit,
		"size":             limit,
		"track_total_hits": true,
		"sort": []map[string]any{
			{"created_at": map[string]any{"order": "desc"}},
		},
		"query": map[string]any{
			"bool": map[string]any{
				"filter": []map[string]any{
					{"term": map[string]any{"sender_account_id": senderAccountID}},
				},
				"must": []map[string]any{
					{
						"bool": map[string]any{
							"should":               should,
							"minimum_should_match": 1,
						},
					},
				},
			},
		},
	}

	status, body, err := c.doJSON(ctx, http.MethodPost, "/"+TransactionsIndex+"/_search", payload)
	if err != nil {
		return nil, 0, err
	}
	if status < 200 || status >= 300 {
		return nil, 0, fmt.Errorf("opensearch search failed (%d): %s", status, string(body))
	}

	var result struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source transactionDoc `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, 0, err
	}

	items := make([]models.Transaction, 0, len(result.Hits.Hits))
	for i := range result.Hits.Hits {
		d := result.Hits.Hits[i].Source
		items = append(items, models.Transaction{
			ID:                       d.ID,
			ReferenceNumber:          d.ReferenceNumber,
			SenderAccountID:          d.SenderAccountID,
			BeneficiaryID:            d.BeneficiaryID,
			BeneficiaryName:          d.BeneficiaryName,
			BeneficiaryAccountNumber: d.BeneficiaryAccountNumber,
			Amount:                   d.Amount,
			Currency:                 d.Currency,
			Description:              d.Description,
			Status:                   d.Status,
			ReviewedBy:               d.ReviewedBy,
			ReviewedAt:               d.ReviewedAt,
			CreatedAt:                d.CreatedAt,
			UpdatedAt:                d.UpdatedAt,
		})
	}

	return items, result.Hits.Total.Value, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any) (int, []byte, error) {
	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, err
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return 0, nil, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.username != "" {
		req.SetBasicAuth(c.username, c.password)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, body, nil
}

func toDoc(tx *models.Transaction) transactionDoc {
	return transactionDoc{
		ID:                       tx.ID,
		ReferenceNumber:          tx.ReferenceNumber,
		SenderAccountID:          tx.SenderAccountID,
		BeneficiaryID:            tx.BeneficiaryID,
		BeneficiaryName:          tx.BeneficiaryName,
		BeneficiaryAccountNumber: tx.BeneficiaryAccountNumber,
		Amount:                   tx.Amount,
		AmountText:               fmt.Sprintf("%.2f", tx.Amount),
		Currency:                 tx.Currency,
		Description:              tx.Description,
		Status:                   tx.Status,
		ReviewedBy:               tx.ReviewedBy,
		ReviewedAt:               tx.ReviewedAt,
		CreatedAt:                tx.CreatedAt,
		UpdatedAt:                tx.UpdatedAt,
	}
}
