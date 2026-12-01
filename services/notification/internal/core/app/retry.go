package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/Mazik-kun/mini-core/services/notification/internal/core/domain"
)

type RetryWorker struct {
	repo   domain.Repository
	dlq    domain.DLQPublisher
	sender domain.Sender
	policy domain.RetryPolicy
	log    *slog.Logger
}

func NewRetryWorker(
	r domain.Repository,
	dlq domain.DLQPublisher,
	sender domain.Sender,
	p domain.RetryPolicy,
	log *slog.Logger,
) *RetryWorker {
	return &RetryWorker{repo: r, dlq: dlq, sender: sender, policy: p, log: log}
}

func (w *RetryWorker) Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			items, err := w.repo.ClaimPending(ctx, 20)
			if err != nil {
				w.log.Error("claim pending", "err", err)
				continue
			}
			for _, n := range items {
				w.process(ctx, n)
			}
		}
	}
}

func (w *RetryWorker) process(ctx context.Context, n domain.Notification) {
	if err := w.sender.Send(ctx, n); err != nil {
		if n.Attempts >= w.policy.MaxAttempts {
			if err := w.repo.MarkFailed(ctx, n.ID, err.Error()); err != nil {
				w.log.Error("mark failed", "err", err)
			}
			if err := w.dlq.Publish(ctx, n, err.Error()); err != nil {
				w.log.Error("dlq publish", "err", err)
			}
			return
		}
		next := time.Now().Add(w.policy.Backoff(n.Attempts))
		if err := w.repo.Reschedule(ctx, n.ID, err.Error(), next); err != nil {
			w.log.Error("reschedule", "err", err)
		}
		return
	}
	if err := w.repo.MarkSent(ctx, n.ID); err != nil {
		w.log.Error("mark sent", "err", err)
	}
}