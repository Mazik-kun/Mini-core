package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	kafkautil "github.com/Mazik-kun/mini-core/pkg/kafka"
	"github.com/Mazik-kun/mini-core/services/ledger/internal/adapters/outbound/postgres/db"
	"github.com/segmentio/kafka-go"
)

type OutboxWorker struct {
	q      *db.Queries
	writer *kafka.Writer
	log    *slog.Logger
}

func NewOutboxWorker(q *db.Queries, brokers []string, topic string, log *slog.Logger) *OutboxWorker {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	return &OutboxWorker{q: q, writer: w, log: log}
}

func (w *OutboxWorker) Run(ctx context.Context) error {
	w.log.Info("outbox worker started", "topic", w.writer.Topic)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	defer w.writer.Close()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			events, err := w.q.GetPendingOutboxEvents(ctx)
			if err != nil {
				w.log.Error("outbox: failed to fetch events", "error", err)
				continue
			}
			for _, event := range events {
				// Оборачиваем payload в envelope — консьюмеры ждут именно его.
				env, err := kafkautil.NewEnvelope(event.EventType, json.RawMessage(event.Payload))
				if err != nil {
					w.log.Error("outbox: build envelope", "error", err)
					break
				}
				raw, err := json.Marshal(env)
				if err != nil {
					w.log.Error("outbox: marshal envelope", "error", err)
					break
				}

				err = w.writer.WriteMessages(ctx, kafka.Message{
					Key:   []byte(env.EventID),
					Value: raw,
				})
				if err != nil {
					w.log.Error("outbox: failed to send to kafka", "error", err)
					break
				}

				if err := w.q.MarkOutboxEventAsSent(ctx, event.ID); err != nil {
					w.log.Error("outbox: failed to mark as sent", "error", err)
				} else {
					w.log.Debug("outbox: event sent", "event_id", env.EventID, "type", event.EventType)
				}
			}
		}
	}
}