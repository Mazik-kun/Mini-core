package postgres

import (
	"context"

	"github.com/Mazik-kun/mini-core/services/antifraud/internal/adapters/outbound/postgres/db"
	"github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type CheckRepo struct{ q *db.Queries }

func NewCheckRepo(q *db.Queries) *CheckRepo { return &CheckRepo{q: q} }

func (r *CheckRepo) Create(ctx context.Context, c domain.Check) (domain.Check, error) {
	triggered := c.TriggeredRules
	if triggered == nil {
		triggered = []string{} // NOT NULL DEFAULT '{}' — но nil при передаче в pgx = NULL
	}

	row, err := r.q.CreateCheck(ctx, db.CreateCheckParams{
		ID:             c.ID,
		FromAccountID:  c.FromAccountID,
		ToAccountID:    c.ToAccountID,
		Amount:         c.Amount,
		Currency:       c.Currency,
		Verdict:        string(c.Verdict),
		TriggeredRules: triggered,
	})
	if err != nil {
		return domain.Check{}, err
	}
	c.CreatedAt = row.CreatedAt.Time
	return c, nil
}