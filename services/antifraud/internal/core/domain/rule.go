package domain

import (
    "context"
    "encoding/json"
    "errors"
    "github.com/google/uuid"
)

type RuleName string

const (
    RuleSingleLimit  RuleName = "single_limit"
    RuleVelocity     RuleName = "velocity"
    RuleDailyLimit   RuleName = "daily_limit"
    RuleSelfTransfer RuleName = "self_transfer"
)

type Rule struct {
    ID        uuid.UUID
    Name      string
    Enabled   bool
    Params    json.RawMessage
    CreatedAt, UpdatedAt string
}

type CheckInput struct {
    FromAccountID uuid.UUID
    ToAccountID   uuid.UUID
    Amount        int64
    Currency      string
    CustomerID    uuid.UUID
}

type RuleResult struct {
    Triggered bool
    Reason    string
}

type RuleEvaluator interface {
    Name() string
    Check(ctx context.Context, in CheckInput) (RuleResult, error)
}

var ErrRuleNotFound = errors.New("rule not found")
var ErrInvalidParams = errors.New("invalid rule params")