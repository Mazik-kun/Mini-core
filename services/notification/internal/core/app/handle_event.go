package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	kafkautil "github.com/Mazik-kun/mini-core/pkg/kafka"
	"github.com/Mazik-kun/mini-core/services/notification/internal/core/domain"
)

type HandleEventUseCase struct {
	repo domain.Repository
	log  *slog.Logger
}

func NewHandleEventUseCase(r domain.Repository, log *slog.Logger) *HandleEventUseCase {
	return &HandleEventUseCase{repo: r, log: log}
}

type ledgerPayload struct {
	FromAccountID  string `json:"from_account_id"`
	ToAccountID    string `json:"to_account_id"`
	TransactionID  string `json:"transaction_id"`
	Amount         int64  `json:"amount"`
	FromCustomerID string `json:"from_customer_id"`
	ToCustomerID   string `json:"to_customer_id"`
	Reasons        []string `json:"reasons,omitempty"`
}

type kycPayload struct {
	CustomerID string `json:"customer_id"`
	Reason     string `json:"reason,omitempty"`
}

func (uc *HandleEventUseCase) Handle(ctx context.Context, env kafkautil.Envelope) error {
	targets, err := toNotifications(env)
	if err != nil {
		return err
	}
	for _, n := range targets {
		if _, err := uc.repo.Create(ctx, n); err != nil {
			if errors.Is(err, domain.ErrDuplicate) {
				return nil
			}
			return fmt.Errorf("create notification: %w", err)
		}
	}
	uc.log.Info("notifications queued", "event_id", env.EventID, "event_type", env.EventType, "count", len(targets))
	return nil
}

func toNotifications(env kafkautil.Envelope) ([]domain.Notification, error) {
	newN := func(recipient uuid.UUID, eventID string) domain.Notification {
		return domain.Notification{
			ID:              uuid.New(),
			EventID:         eventID,
			EventType:       env.EventType,
			RecipientUserID: recipient,
			Payload:         env.Payload,
			Status:          domain.StatusPending,
		}
	}

	switch env.EventType {
	case "kyc.application_approved", "kyc.application_rejected", "kyc.docs_requested":
		var p kycPayload
		if err := env.UnmarshalPayload(&p); err != nil {
			return nil, err
		}
		uid, err := uuid.Parse(p.CustomerID)
		if err != nil {
			return nil, err
		}
		return []domain.Notification{newN(uid, env.EventID)}, nil

	case "ledger.transaction_completed", "ledger.transaction_declined":
		var p ledgerPayload
		if err := env.UnmarshalPayload(&p); err != nil {
			return nil, err
		}
		var out []domain.Notification
		if p.FromCustomerID != "" {
			if id, err := uuid.Parse(p.FromCustomerID); err == nil {
				out = append(out, newN(id, env.EventID+":from"))
			}
		}
		if p.ToCustomerID != "" && p.ToCustomerID != p.FromCustomerID {
			if id, err := uuid.Parse(p.ToCustomerID); err == nil {
				out = append(out, newN(id, env.EventID+":to"))
			}
		}
		return out, nil

	case "auth.user_registered", "user_registered":
		var p struct{ UserID string `json:"user_id"` }
		_ = env.UnmarshalPayload(&p)
		if p.UserID == "" {
			return nil, nil
		}
		uid, err := uuid.Parse(p.UserID)
		if err != nil {
			return nil, err
		}
		return []domain.Notification{newN(uid, env.EventID)}, nil
	}
	return nil, nil
}