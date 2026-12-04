package events

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	StreamTransfers        = "aurixpay:transfers"
	EventTransferCompleted = "transfer.completed"
)

type TransferCompletedEvent struct {
	EventType                string    `json:"event_type"`
	TransactionID            string    `json:"transaction_id"`
	ReferenceNumber          string    `json:"reference_number"`
	SenderUserID             string    `json:"sender_user_id"`
	SenderAccountID          string    `json:"sender_account_id"`
	RecipientUserID          string    `json:"recipient_user_id,omitempty"`
	BeneficiaryName          string    `json:"beneficiary_name"`
	BeneficiaryAccountNumber string    `json:"beneficiary_account_number"`
	Amount                   float64   `json:"amount"`
	Currency                 string    `json:"currency"`
	Description              string    `json:"description,omitempty"`
	CreatedAt                time.Time `json:"created_at"`
}

type Publisher interface {
	PublishTransferCompleted(ctx context.Context, event TransferCompletedEvent) error
}

type redisStreamPublisher struct {
	rdb *redis.Client
}

func NewRedisStreamPublisher(rdb *redis.Client) Publisher {
	return &redisStreamPublisher{rdb: rdb}
}

func (p *redisStreamPublisher) PublishTransferCompleted(ctx context.Context, event TransferCompletedEvent) error {
	if p.rdb == nil {
		return nil
	}

	if event.EventType == "" {
		event.EventType = EventTransferCompleted
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: StreamTransfers,
		MaxLen: 10000,
		Approx: true,
		Values: map[string]any{
			"payload": string(payload),
		},
	}).Err()
}
