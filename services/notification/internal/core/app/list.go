package app

import (
	"context"

	"github.com/Mazik-kun/mini-core/services/notification/internal/core/domain"
)

type ListUseCase struct {
	repo domain.Repository
}

func NewListUseCase(r domain.Repository) *ListUseCase { return &ListUseCase{repo: r} }

func (uc *ListUseCase) List(ctx context.Context, eventType, status string, limit, offset int32) ([]domain.Notification, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return uc.repo.List(ctx, eventType, status, limit, offset)
}