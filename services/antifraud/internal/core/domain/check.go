package domain

import (
    "github.com/google/uuid"
    "time"
)

type Verdict string
const (
    VerdictAllow Verdict = "ALLOW"
    VerdictDeny  Verdict = "DENY"
)

type Check struct {
    ID             uuid.UUID
    FromAccountID  uuid.UUID
    ToAccountID    uuid.UUID
    Amount         int64
    Currency       string
    Verdict        Verdict
    TriggeredRules []string
    CreatedAt      time.Time
}

type CheckResult struct {
    Verdict        Verdict
    Reasons        []string
    RiskScore      float64
}