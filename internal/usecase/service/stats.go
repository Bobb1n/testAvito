package service

import (
	"context"
	"fmt"

	"testAvito/internal/domain/models"
	"testAvito/internal/repository"
	"testAvito/internal/usecase"
)

type StatsService struct {
	statsRepo repository.StatsRepository
}

func NewStatsService(statsRepo repository.StatsRepository) usecase.StatsService {
	return &StatsService{
		statsRepo: statsRepo,
	}
}

func (s *StatsService) GetUserStats(ctx context.Context) ([]*models.UserStats, error) {
	stats, err := s.statsRepo.GetUserStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user stats: %w", err)
	}

	return stats, nil
}
