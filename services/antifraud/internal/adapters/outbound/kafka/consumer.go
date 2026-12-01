package kafka

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	kafkautil "github.com/Mazik-kun/mini-core/pkg/kafka"
	"github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type Consumer struct {
	brokers []string
	topic   string
	groupID string
	dedupe  kafkautil.DedupeStore
	agg     domain.AggregatesRepository
	log     *slog.Logger
}

func NewConsumer(brokers []string, topic, groupID string, dedupe kafkautil.DedupeStore, agg domain.AggregatesRepository, log *slog.Logger) *Consumer {
	return &Consumer{brokers: brokers, topic: topic, groupID: groupID, dedupe: dedupe, agg: agg, log: log}
}

func (c *Consumer) Run(ctx context.Context) error {
	return kafkautil.NewConsumer(c.brokers).Subscribe(ctx, c.topic, c.groupID, c.handle)
}

type ledgerPayload struct {
	TransactionID  string `json:"transaction_id"`
	FromAccountID  string `json:"from_account_id"`
	Amount         int64  `json:"amount"`
}

func (c *Consumer) handle(ctx context.Context, env kafkautil.Envelope) error {
	if env.EventType != "ledger.transaction_completed" {
		return nil
	}

	done, err := c.dedupe.MarkProcessed(ctx, env.EventID)
	if err != nil {
		return err
	}
	if done {
		return nil
	}

	var p ledgerPayload
	if err := env.UnmarshalPayload(&p); err != nil {
		return err
	}
	fromID, err := uuid.Parse(p.FromAccountID)
	if err != nil {
		return err
	}

	day := time.Now().UTC().Format("2006-01-02")
	return c.agg.UpsertDailyTotal(ctx, fromID, day, p.Amount)
}