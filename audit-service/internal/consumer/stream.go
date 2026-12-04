package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/rajan-marasini/AurixPay-Lite/audit-service/internal/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	StreamTransfers = "aurixpay:transfers"
	ConsumerGroup   = "audit-service-group"
	ConsumerName    = "audit-worker-1"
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

type StreamConsumer struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewStreamConsumer(db *gorm.DB, rdb *redis.Client) *StreamConsumer {
	return &StreamConsumer{db: db, rdb: rdb}
}

func (c *StreamConsumer) Start(ctx context.Context) {
	if err := c.ensureGroup(ctx); err != nil {
		slog.Error("Failed to initialize Redis stream consumer group", "error", err.Error())
		return
	}

	slog.Info("Redis stream consumer started", "stream", StreamTransfers, "group", ConsumerGroup)

	c.readBatch(ctx, "0")

	for {
		if ctx.Err() != nil {
			slog.Info("Redis stream consumer stopped")
			return
		}
		c.readBatch(ctx, ">")
	}
}

func (c *StreamConsumer) ensureGroup(ctx context.Context) error {
	err := c.rdb.XGroupCreateMkStream(ctx, StreamTransfers, ConsumerGroup, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}
	return nil
}

func (c *StreamConsumer) readBatch(ctx context.Context, startID string) {
	streams, err := c.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    ConsumerGroup,
		Consumer: ConsumerName,
		Streams:  []string{StreamTransfers, startID},
		Count:    10,
		Block:    2 * time.Second,
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) || errors.Is(err, context.Canceled) {
			return
		}
		slog.Warn("Failed to read from Redis stream", "error", err.Error())
		time.Sleep(time.Second)
		return
	}

	for _, stream := range streams {
		for _, msg := range stream.Messages {
			if err := c.handleMessage(ctx, msg); err != nil {
				slog.Error("Failed to process stream message", "message_id", msg.ID, "error", err.Error())
				continue
			}

			if err := c.rdb.XAck(ctx, StreamTransfers, ConsumerGroup, msg.ID).Err(); err != nil {
				slog.Warn("Failed to acknowledge stream message", "message_id", msg.ID, "error", err.Error())
			}
		}
	}
}

func (c *StreamConsumer) handleMessage(ctx context.Context, msg redis.XMessage) error {
	rawPayload, ok := msg.Values["payload"].(string)
	if !ok || rawPayload == "" {
		return errors.New("missing payload field in stream message")
	}

	var event TransferCompletedEvent
	if err := json.Unmarshal([]byte(rawPayload), &event); err != nil {
		return err
	}

	return c.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		audit := models.AuditLog{
			EventType:       event.EventType,
			TransactionID:   event.TransactionID,
			ReferenceNumber: event.ReferenceNumber,
			ActorUserID:     event.SenderUserID,
			Amount:          event.Amount,
			Currency:        event.Currency,
			Summary: fmt.Sprintf(
				"Transfer %s of %.2f %s to %s (%s)",
				event.ReferenceNumber, event.Amount, event.Currency, event.BeneficiaryName, event.BeneficiaryAccountNumber,
			),
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&audit).Error; err != nil {
			return err
		}

		senderNotif := models.Notification{
			UserID:        event.SenderUserID,
			TransactionID: event.TransactionID,
			Title:         "Transfer Sent",
			Message:       fmt.Sprintf("Sent %.2f %s to %s (Ref: %s)", event.Amount, event.Currency, event.BeneficiaryName, event.ReferenceNumber),
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&senderNotif).Error; err != nil {
			return err
		}

		if event.RecipientUserID != "" && event.RecipientUserID != event.SenderUserID {
			recipientNotif := models.Notification{
				UserID:        event.RecipientUserID,
				TransactionID: event.TransactionID,
				Title:         "Transfer Received",
				Message:       fmt.Sprintf("Received %.2f %s (Ref: %s)", event.Amount, event.Currency, event.ReferenceNumber),
			}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&recipientNotif).Error; err != nil {
				return err
			}
		}

		slog.Info("Recorded audit log and notifications", "reference", event.ReferenceNumber, "transaction_id", event.TransactionID)
		return nil
	})
}
