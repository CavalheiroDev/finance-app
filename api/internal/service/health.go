package service

import (
	"context"
	"time"

	"github.com/CavalheiroDev/finance-app/api/internal/repository"
)

type Health struct {
	repository *repository.Health
}

func NewHealth(repository *repository.Health) *Health {
	return &Health{repository: repository}
}

func (s *Health) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	return s.repository.Check(ctx)
}
