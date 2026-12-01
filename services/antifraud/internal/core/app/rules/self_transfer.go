package rules

import (
    "context"
    "encoding/json"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type SelfTransfer struct{}

func NewSelfTransfer(_ json.RawMessage) (*SelfTransfer, error) { return &SelfTransfer{}, nil }
func (*SelfTransfer) Name() string { return string(domain.RuleSelfTransfer) }
func (*SelfTransfer) Check(_ context.Context, in domain.CheckInput) (domain.RuleResult, error) {
    if in.FromAccountID == in.ToAccountID {
        return domain.RuleResult{Triggered: true, Reason: "from and to account are the same"}, nil
    }
    return domain.RuleResult{}, nil
}