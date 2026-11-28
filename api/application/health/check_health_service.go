package health

import (
	"context"
	"time"
)

type HealthRepository interface {
	Check(context.Context) error
}

type CheckHealthService struct {
	repository HealthRepository
}

func NewCheckHealthService(repository HealthRepository) *CheckHealthService {
	return &CheckHealthService{repository: repository}
}

func (s *CheckHealthService) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	return s.repository.Check(ctx)
}
