package transaction

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/cache"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/events"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/search"
	"github.com/redis/go-redis/v9"
)

const (
	defaultPage  = 1
	defaultLimit = 10
	maxLimit     = 100
)

type Service interface {
	Transfer(ctx context.Context, userID string, req *CreateTransferRequest) (*TransactionResponse, error)
	ListCustomerTransactions(ctx context.Context, userID string, filter CustomerTransactionFilter) (*PaginatedTransactionsResponse, error)
	ListStaffTransactions(ctx context.Context, filter StaffTransactionFilter) (*PaginatedTransactionsResponse, error)
	ReviewTransaction(ctx context.Context, staffUserID, txID string, status models.TransactionStatus) (*TransactionResponse, error)
}

type service struct {
	repo      Repository
	rdb       *redis.Client
	publisher events.Publisher
	search    *search.Client
}

func NewService(repo Repository, rdb *redis.Client, publisher events.Publisher, searchClient *search.Client) Service {
	return &service{repo: repo, rdb: rdb, publisher: publisher, search: searchClient}
}

func (s *service) Transfer(ctx context.Context, userID string, req *CreateTransferRequest) (*TransactionResponse, error) {
	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount <= 0 {
		return nil, ErrInvalidAmount
	}

	amount := math.Round(req.Amount*100) / 100
	if math.Abs(req.Amount-amount) > 1e-6 || amount <= 0 {
		return nil, ErrInvalidAmountPrecision
	}

	sender, err := s.repo.FindAccountByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if sender == nil {
		return nil, ErrAccountNotFound
	}

	beneficiary, err := s.repo.FindBeneficiaryByIDAndUserID(ctx, req.BeneficiaryID, userID)
	if err != nil {
		return nil, err
	}
	if beneficiary == nil {
		return nil, ErrBeneficiaryNotFound
	}
	if beneficiary.AccountNumber == sender.AccountNumber {
		return nil, ErrSelfTransfer
	}
	if math.Round(sender.Balance*100) < math.Round(amount*100) {
		return nil, ErrInsufficientBalance
	}

	ref, err := generateReferenceNumber()
	if err != nil {
		return nil, err
	}

	beneficiaryID := beneficiary.ID
	txModel := &models.Transaction{
		ReferenceNumber:          ref,
		SenderAccountID:          sender.ID,
		BeneficiaryID:            &beneficiaryID,
		BeneficiaryName:          beneficiary.Name,
		BeneficiaryAccountNumber: beneficiary.AccountNumber,
		Amount:                   amount,
		Currency:                 sender.Currency,
		Description:              strings.TrimSpace(req.Description),
		Status:                   models.TransactionStatusCompleted,
	}

	recipientUserID, err := s.repo.ExecuteTransfer(ctx, userID, txModel)
	if err != nil {
		return nil, err
	}

	keys := []string{cache.DashboardKey(userID)}
	if recipientUserID != "" && recipientUserID != userID {
		keys = append(keys, cache.DashboardKey(recipientUserID))
	}
	if err := cache.Delete(ctx, s.rdb, keys...); err != nil {
		slog.Warn("failed to invalidate dashboard cache", "error", err)
	}

	if s.publisher != nil {
		err := s.publisher.PublishTransferCompleted(ctx, events.TransferCompletedEvent{
			EventType:                events.EventTransferCompleted,
			TransactionID:            txModel.ID,
			ReferenceNumber:          txModel.ReferenceNumber,
			SenderUserID:             userID,
			SenderAccountID:          txModel.SenderAccountID,
			RecipientUserID:          recipientUserID,
			BeneficiaryName:          txModel.BeneficiaryName,
			BeneficiaryAccountNumber: txModel.BeneficiaryAccountNumber,
			Amount:                   txModel.Amount,
			Currency:                 txModel.Currency,
			Description:              txModel.Description,
			CreatedAt:                txModel.CreatedAt,
		})
		if err != nil {
			slog.Warn("failed to publish transfer completed event", "error", err)
		}
	}

	if s.search != nil {
		if err := s.search.IndexTransaction(ctx, txModel); err != nil {
			slog.Warn("failed to index transaction in opensearch", "error", err)
		}
	}

	return toTransactionResponse(txModel), nil
}

func (s *service) ListCustomerTransactions(ctx context.Context, userID string, filter CustomerTransactionFilter) (*PaginatedTransactionsResponse, error) {
	acc, err := s.repo.FindAccountByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if acc == nil {
		return nil, ErrAccountNotFound
	}

	filter.Page, filter.Limit = normalizePagination(filter.Page, filter.Limit)
	filter.Query = strings.TrimSpace(filter.Query)

	if filter.Query != "" && s.search != nil {
		items, total, err := s.search.SearchCustomerTransactions(ctx, acc.ID, filter.Query, filter.Page, filter.Limit)
		if err == nil {
			return toPaginatedResponse(items, filter.Page, filter.Limit, total), nil
		}
		slog.Warn("opensearch query failed, falling back to PostgreSQL", "error", err)
	}

	items, total, err := s.repo.ListCustomerTransactions(ctx, acc.ID, filter)
	if err != nil {
		return nil, err
	}

	return toPaginatedResponse(items, filter.Page, filter.Limit, total), nil
}

func (s *service) ListStaffTransactions(ctx context.Context, filter StaffTransactionFilter) (*PaginatedTransactionsResponse, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, ErrInvalidFilter
	}
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return nil, ErrInvalidFilter
	}
	if (filter.MinAmount != nil && *filter.MinAmount < 0) || (filter.MaxAmount != nil && *filter.MaxAmount < 0) {
		return nil, ErrInvalidFilter
	}
	if filter.MinAmount != nil && filter.MaxAmount != nil && *filter.MinAmount > *filter.MaxAmount {
		return nil, ErrInvalidFilter
	}

	filter.Page, filter.Limit = normalizePagination(filter.Page, filter.Limit)

	items, total, err := s.repo.ListAllTransactions(ctx, filter)
	if err != nil {
		return nil, err
	}

	return toPaginatedResponse(items, filter.Page, filter.Limit, total), nil
}

func (s *service) ReviewTransaction(ctx context.Context, staffUserID, txID string, status models.TransactionStatus) (*TransactionResponse, error) {
	if status != models.TransactionStatusFlagged && status != models.TransactionStatusApproved {
		return nil, ErrInvalidFilter
	}

	updated, err := s.repo.UpdateTransactionStatus(ctx, txID, status, staffUserID, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, ErrTransactionNotFound
	}

	if ownerUserID, err := s.repo.FindUserIDByAccountID(ctx, updated.SenderAccountID); err == nil && ownerUserID != "" {
		if err := cache.Delete(ctx, s.rdb, cache.DashboardKey(ownerUserID)); err != nil {
			slog.Warn("failed to invalidate dashboard cache", "error", err)
		}
	}

	if s.search != nil {
		if err := s.search.IndexTransaction(ctx, updated); err != nil {
			slog.Warn("failed to update transaction in opensearch", "error", err)
		}
	}

	return toTransactionResponse(updated), nil
}

func normalizePagination(page, limit int) (int, int) {
	if page < 1 {
		page = defaultPage
	}
	if limit < 1 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return page, limit
}

func generateReferenceNumber() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("AXP-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(b))), nil
}
