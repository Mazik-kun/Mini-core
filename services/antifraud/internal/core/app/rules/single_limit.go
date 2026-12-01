package rules

import (
    "context"
    "encoding/json"
    "fmt"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type SingleLimit struct{ params struct{ MaxAmount int64 `json:"max_amount"` } }

func NewSingleLimit(raw json.RawMessage) (*SingleLimit, error) {
    r := &SingleLimit{}
    if err := json.Unmarshal(raw, &r.params); err != nil {
        return nil, fmt.Errorf("single_limit params: %w", err)
    }
    return r, nil
}
func (r *SingleLimit) Name() string { return string(domain.RuleSingleLimit) }
func (r *SingleLimit) Check(_ context.Context, in domain.CheckInput) (domain.RuleResult, error) {
    if in.Amount > r.params.MaxAmount {
        return domain.RuleResult{
            Triggered: true,
            Reason:    fmt.Sprintf("amount %d exceeds single limit %d", in.Amount, r.params.MaxAmount),
        }, nil
    }
    return domain.RuleResult{}, nil
}