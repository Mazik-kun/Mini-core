package kafka

import (
	"context"
	"log/slog"

	kafkautil "github.com/Mazik-kun/mini-core/pkg/kafka"
	"github.com/Mazik-kun/mini-core/services/notification/internal/core/app"
)

type Consumer struct {
	brokers []string
	topic   string
	groupID string
	handle  *app.HandleEventUseCase
	log     *slog.Logger
}

func NewConsumer(
	brokers []string,
	topic, groupID string,
	handle *app.HandleEventUseCase,
	log *slog.Logger,
) *Consumer {
	return &Consumer{brokers: brokers, topic: topic, groupID: groupID, handle: handle, log: log}
}

func (c *Consumer) Run(ctx context.Context) error {
	return kafkautil.NewConsumer(c.brokers).Subscribe(ctx, c.topic, c.groupID, c.handleEnvelope)
}

func (c *Consumer) handleEnvelope(ctx context.Context, env kafkautil.Envelope) error {
	return c.handle.Handle(ctx, env)
}