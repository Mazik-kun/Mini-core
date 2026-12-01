package app

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/Mazik-kun/mini-core/services/notification/internal/core/domain"
)

// MockSender эмулирует отправку. FailEvery=0 — всегда успех; >0 — каждая N-я попытка вернёт ошибку.
// Для acceptance-теста DLQ поставьте FailEvery=1.
type MockSender struct {
	FailEvery int
	counter   atomic.Int64
}

func NewMockSender(failEvery int) *MockSender { return &MockSender{FailEvery: failEvery} }

func (m *MockSender) Send(_ context.Context, _ domain.Notification) error {
	n := m.counter.Add(1)
	if m.FailEvery > 0 && int(n)%m.FailEvery == 0 {
		return errors.New("simulated send failure")
	}
	return nil
}

var _ domain.Sender = (*MockSender)(nil)