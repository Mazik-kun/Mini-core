package app

import (
    "context"
    "encoding/json"
    "fmt"
    "github.com/google/uuid"
    "github.com/Mazik-kun/mini-core/services/antifraud/internal/core/domain"
)

type UpdateRuleUseCase struct{ rules domain.RuleRepository }

func NewUpdateRuleUseCase(r domain.RuleRepository) *UpdateRuleUseCase { return &UpdateRuleUseCase{rules: r} }

func (uc *UpdateRuleUseCase) Update(ctx context.Context, id uuid.UUID, enabled bool, paramsJSON string) (domain.Rule, error) {
    if !json.Valid([]byte(paramsJSON)) {
        return domain.Rule{}, fmt.Errorf("invalid params json")
    }
    return uc.rules.Update(ctx, id, enabled, []byte(paramsJSON))
}