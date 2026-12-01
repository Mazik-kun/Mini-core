package postgres

import (
    "context"
    "errors"
    "github.com/google/uuid"
    "github.com/jackc/pgx/v5"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/adapters/outbound/postgres/db"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type RuleRepo struct{ q *db.Queries }
func NewRuleRepo(q *db.Queries) *RuleRepo { return &RuleRepo{q: q} }

func (r *RuleRepo) ListEnabled(ctx context.Context) ([]domain.Rule, error) {
    rows, err := r.q.ListEnabledRules(ctx)
    if err != nil { return nil, err }
    out := make([]domain.Rule, 0, len(rows))
    for _, x := range rows { out = append(out, toDomainRule(x)) }
    return out, nil
}
func (r *RuleRepo) List(ctx context.Context, limit, offset int32) ([]domain.Rule, error) {
    rows, err := r.q.ListRules(ctx, db.ListRulesParams{Limit: limit, Offset: offset})
    if err != nil { return nil, err }
    out := make([]domain.Rule, 0, len(rows))
    for _, x := range rows { out = append(out, toDomainRule(x)) }
    return out, nil
}
func (r *RuleRepo) Count(ctx context.Context) (int64, error) { return r.q.CountRules(ctx) }
func (r *RuleRepo) GetByID(ctx context.Context, id uuid.UUID) (domain.Rule, error) {
    x, err := r.q.GetRuleByID(ctx, id)
    if errors.Is(err, pgx.ErrNoRows) { return domain.Rule{}, domain.ErrRuleNotFound }
    if err != nil { return domain.Rule{}, err }
    return toDomainRule(x), nil
}
func (r *RuleRepo) Update(ctx context.Context, id uuid.UUID, enabled bool, params []byte) (domain.Rule, error) {
    x, err := r.q.UpdateRule(ctx, db.UpdateRuleParams{ID: id, Enabled: enabled, Params: params})
    if errors.Is(err, pgx.ErrNoRows) { return domain.Rule{}, domain.ErrRuleNotFound }
    if err != nil { return domain.Rule{}, err }
    return toDomainRule(x), nil
}

func toDomainRule(x db.Rule) domain.Rule {
    return domain.Rule{
        ID:      x.ID,
        Name:    x.Name,
        Enabled: x.Enabled,
        Params:  x.Params,
    }
}