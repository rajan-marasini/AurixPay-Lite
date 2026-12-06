package transaction

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/events"
	"github.com/rajan-marasini/AurixPay-Lite/account-service/internal/models"
)

type mockRepo struct {
	accounts      map[string]*models.Account
	beneficiaries map[string]*models.Beneficiary
	executeCalled bool
}

func (m *mockRepo) FindAccountByUserID(_ context.Context, userID string) (*models.Account, error) {
	return m.accounts[userID], nil
}

func (m *mockRepo) FindUserIDByAccountID(_ context.Context, accountID string) (string, error) {
	for _, acc := range m.accounts {
		if acc.ID == accountID {
			return acc.UserID, nil
		}
	}
	return "", nil
}

func (m *mockRepo) FindBeneficiaryByIDAndUserID(_ context.Context, beneficiaryID, userID string) (*models.Beneficiary, error) {
	b := m.beneficiaries[beneficiaryID]
	if b == nil || b.UserID != userID {
		return nil, nil
	}
	return b, nil
}

func (m *mockRepo) ExecuteTransfer(_ context.Context, userID string, tx *models.Transaction) (string, error) {
	m.executeCalled = true

	sender := m.accounts[userID]
	if sender == nil {
		return "", ErrAccountNotFound
	}
	if math.Round(sender.Balance*100) < math.Round(tx.Amount*100) {
		return "", ErrInsufficientBalance
	}

	sender.Balance = (math.Round(sender.Balance*100) - math.Round(tx.Amount*100)) / 100

	var recipientUserID string
	for _, acc := range m.accounts {
		if acc.AccountNumber == tx.BeneficiaryAccountNumber {
			acc.Balance = (math.Round(acc.Balance*100) + math.Round(tx.Amount*100)) / 100
			recipientUserID = acc.UserID
		}
	}

	tx.ID = "01938f10-0000-7000-8300-000000000099"
	tx.CreatedAt = time.Now().UTC()
	tx.UpdatedAt = tx.CreatedAt
	return recipientUserID, nil
}

func (m *mockRepo) ListCustomerTransactions(_ context.Context, _ string, _ CustomerTransactionFilter) ([]models.Transaction, int64, error) {
	return nil, 0, nil
}

func (m *mockRepo) ListAllTransactions(_ context.Context, _ StaffTransactionFilter) ([]models.Transaction, int64, error) {
	return nil, 0, nil
}

func (m *mockRepo) UpdateTransactionStatus(_ context.Context, _ string, _ models.TransactionStatus, _ string, _ time.Time) (*models.Transaction, error) {
	return nil, nil
}

type mockPublisher struct {
	events []events.TransferCompletedEvent
}

func (p *mockPublisher) PublishTransferCompleted(_ context.Context, event events.TransferCompletedEvent) error {
	p.events = append(p.events, event)
	return nil
}

func newSeededMockRepo() *mockRepo {
	return &mockRepo{
		accounts: map[string]*models.Account{
			"user-1": {ID: "acc-1", UserID: "user-1", AccountNumber: "AXP100000001", Balance: 1000.00, Currency: "USD"},
			"user-2": {ID: "acc-2", UserID: "user-2", AccountNumber: "AXP100000002", Balance: 250.00, Currency: "USD"},
		},
		beneficiaries: map[string]*models.Beneficiary{
			"ben-bob":  {ID: "ben-bob", UserID: "user-1", Name: "Bob Martinez", AccountNumber: "AXP100000002"},
			"ben-self": {ID: "ben-self", UserID: "user-1", Name: "Alice Self", AccountNumber: "AXP100000001"},
		},
	}
}

func TestTransfer_Success(t *testing.T) {
	repo := newSeededMockRepo()
	pub := &mockPublisher{}
	svc := NewService(repo, nil, pub, nil)

	res, err := svc.Transfer(context.Background(), "user-1", &CreateTransferRequest{
		BeneficiaryID: "ben-bob",
		Amount:        125.50,
		Description:   "  Invoice payment  ",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !repo.executeCalled {
		t.Fatal("expected ExecuteTransfer to be called")
	}
	if res.Status != models.TransactionStatusCompleted {
		t.Fatalf("expected status completed, got %s", res.Status)
	}
	if !strings.HasPrefix(res.ReferenceNumber, "AXP-") {
		t.Fatalf("expected reference number prefix AXP-, got %s", res.ReferenceNumber)
	}
	if res.Description != "Invoice payment" {
		t.Fatalf("expected trimmed description, got %q", res.Description)
	}
	if repo.accounts["user-1"].Balance != 874.50 {
		t.Fatalf("expected sender balance 874.50, got %.2f", repo.accounts["user-1"].Balance)
	}
	if repo.accounts["user-2"].Balance != 375.50 {
		t.Fatalf("expected recipient balance 375.50, got %.2f", repo.accounts["user-2"].Balance)
	}

	if len(pub.events) != 1 {
		t.Fatalf("expected 1 published event, got %d", len(pub.events))
	}
	ev := pub.events[0]
	if ev.EventType != events.EventTransferCompleted || ev.ReferenceNumber != res.ReferenceNumber {
		t.Fatalf("unexpected event payload: %+v", ev)
	}
	if ev.SenderUserID != "user-1" || ev.RecipientUserID != "user-2" || ev.Amount != 125.50 {
		t.Fatalf("unexpected event participants/amount: %+v", ev)
	}
}

func TestTransfer_ValidationAndBusinessErrors(t *testing.T) {
	cases := []struct {
		name    string
		req     CreateTransferRequest
		wantErr error
	}{
		{
			name:    "insufficient balance",
			req:     CreateTransferRequest{BeneficiaryID: "ben-bob", Amount: 5000.00},
			wantErr: ErrInsufficientBalance,
		},
		{
			name:    "zero amount",
			req:     CreateTransferRequest{BeneficiaryID: "ben-bob", Amount: 0},
			wantErr: ErrInvalidAmount,
		},
		{
			name:    "negative amount",
			req:     CreateTransferRequest{BeneficiaryID: "ben-bob", Amount: -25.00},
			wantErr: ErrInvalidAmount,
		},
		{
			name:    "more than two decimal places",
			req:     CreateTransferRequest{BeneficiaryID: "ben-bob", Amount: 19.999},
			wantErr: ErrInvalidAmountPrecision,
		},
		{
			name:    "self transfer",
			req:     CreateTransferRequest{BeneficiaryID: "ben-self", Amount: 50.00},
			wantErr: ErrSelfTransfer,
		},
		{
			name:    "beneficiary not found",
			req:     CreateTransferRequest{BeneficiaryID: "ben-missing", Amount: 50.00},
			wantErr: ErrBeneficiaryNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newSeededMockRepo()
			pub := &mockPublisher{}
			svc := NewService(repo, nil, pub, nil)

			_, err := svc.Transfer(context.Background(), "user-1", &tc.req)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
			if repo.executeCalled {
				t.Fatal("ExecuteTransfer should not be called on failed validation")
			}
			if len(pub.events) != 0 {
				t.Fatal("no event should be published when transfer fails")
			}
		})
	}
}
