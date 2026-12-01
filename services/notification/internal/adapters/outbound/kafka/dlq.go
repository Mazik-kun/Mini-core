package kafka

import (
	"context"

	kafkautil "github.com/Mazik-kun/mini-core/pkg/kafka"
	"github.com/Mazik-kun/mini-core/services/notification/internal/core/domain"
)

type DLQ struct {
	producer *kafkautil.Producer
	topic    string
}

func NewDLQ(p *kafkautil.Producer, topic string) *DLQ {
	return &DLQ{producer: p, topic: topic}
}

func (d *DLQ) Publish(ctx context.Context, n domain.Notification, reason string) error {
	env, err := kafkautil.NewEnvelope("notification.failed", map[string]any{
		"notification_id": n.ID.String(),
		"event_id":        n.EventID,
		"event_type":      n.EventType,
		"recipient":       n.RecipientUserID.String(),
		"attempts":        n.Attempts,
		"reason":          reason,
	})
	if err != nil {
		return err
	}
	return d.producer.Publish(ctx, d.topic, env)
}