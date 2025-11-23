package service

import (
	"context"
	"errors"
	"fmt"

	"testAvito/internal/domain/models"
	"testAvito/internal/repository"
	repositoryerrors "testAvito/internal/repository/errors"
	"testAvito/internal/usecase"
	usecaseerrors "testAvito/internal/usecase/errors"
)

type TeamService struct {
	teamRepo repository.TeamRepository
	userRepo repository.UserRepository
	prRepo   repository.PullRequestRepository
}

func NewTeamService(
	teamRepo repository.TeamRepository,
	userRepo repository.UserRepository,
	prRepo repository.PullRequestRepository,
) usecase.TeamService {
	return &TeamService{
		teamRepo: teamRepo,
		userRepo: userRepo,
		prRepo:   prRepo,
	}
}

func (s *TeamService) CreateTeam(ctx context.Context, team *models.Team) (*models.Team, error) {
	teamName := team.TeamName()

	if err := s.teamRepo.CreateTeam(ctx, team); err != nil {
		if errors.Is(err, repositoryerrors.ErrTeamExists) {
			return nil, fmt.Errorf("team %s: %w", teamName, repositoryerrors.ErrTeamExists)
		}
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	return s.teamRepo.GetTeam(ctx, teamName)
}

func (s *TeamService) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	team, err := s.teamRepo.GetTeam(ctx, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get team: %w", err)
	}

	return team, nil
}

func (s *TeamService) UpdateTeam(ctx context.Context, team *models.Team) (*models.Team, error) {
	teamName := team.TeamName()

	exists, err := s.teamRepo.TeamExists(ctx, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to check team existence: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("team %s: %w", teamName, repositoryerrors.ErrTeamNotFound)
	}

	for _, member := range team.Members() {
		currentTeam, err := s.userRepo.GetUserCurrentTeam(ctx, member.UserID())
		if err != nil {
			return nil, fmt.Errorf("failed to get user current team: %w", err)
		}

		if currentTeam != "" && currentTeam != teamName {
			hasOpenPRs, err := s.prRepo.HasOpenPRs(ctx, member.UserID())
			if err != nil {
				return nil, fmt.Errorf("failed to check open PRs for user %s: %w", member.UserID(), err)
			}
			if hasOpenPRs {
				return nil, fmt.Errorf("user %s: %w", member.UserID(), usecaseerrors.ErrUserHasOpenPR)
			}
		}
	}

	if err := s.teamRepo.UpdateTeam(ctx, team); err != nil {
		if errors.Is(err, repositoryerrors.ErrTeamNotFound) {
			return nil, fmt.Errorf("team %s: %w", teamName, repositoryerrors.ErrTeamNotFound)
		}
		return nil, fmt.Errorf("failed to update team: %w", err)
	}

	return s.teamRepo.GetTeam(ctx, teamName)
}
