package service

import (
	"context"
	"time"
)

type HealthRepository interface {
	Check(context.Context) error
}

type Health struct {
	repository HealthRepository
}

func NewHealth(repository HealthRepository) *Health {
	return &Health{repository: repository}
}

func (s *Health) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	return s.repository.Check(ctx)
}
