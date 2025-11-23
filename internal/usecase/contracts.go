package usecase

import (
	"context"
	"testAvito/internal/domain/models"
)

type TeamService interface {
	CreateTeam(ctx context.Context, team *models.Team) (*models.Team, error)
	GetTeam(ctx context.Context, teamName string) (*models.Team, error)
	UpdateTeam(ctx context.Context, team *models.Team) (*models.Team, error)
}

type UserService interface {
	SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error)
	GetUserReviews(ctx context.Context, userID string) ([]*models.PullRequestShort, error)
	DeactivateTeamUsers(ctx context.Context, teamName string) ([]*models.User, error)
}

type PullRequestService interface {
	CreatePR(ctx context.Context, prID, prName, authorID string) (*models.PullRequest, error)
	MergePR(ctx context.Context, prID string) (*models.PullRequest, error)
	ReassignReviewer(ctx context.Context, prID, oldUserID string) (*models.PullRequest, string, error)
}

type StatsService interface {
	GetUserStats(ctx context.Context) ([]*models.UserStats, error)
}

