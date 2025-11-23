package repository

import (
	"context"
	"testAvito/internal/domain/models"
)

type TeamRepository interface {
	CreateTeam(ctx context.Context, team *models.Team) error
	GetTeam(ctx context.Context, teamName string) (*models.Team, error)
	TeamExists(ctx context.Context, teamName string) (bool, error)
	UpdateTeam(ctx context.Context, team *models.Team) error
}

type UserRepository interface {
	CreateOrUpdateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, userID string) (*models.User, error)
	GetActiveUsersByTeam(ctx context.Context, teamName string, excludeUserID string) ([]*models.User, error)
	SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error)
	GetUserCurrentTeam(ctx context.Context, userID string) (string, error)
	DeactivateTeamUsers(ctx context.Context, teamName string) ([]*models.User, error)
	GetTeamUsers(ctx context.Context, teamName string) ([]*models.User, error)
}

type PullRequestRepository interface {
	CreatePR(ctx context.Context, pr *models.PullRequest) error
	GetPR(ctx context.Context, prID string) (*models.PullRequest, error)
	PRExists(ctx context.Context, prID string) (bool, error)
	UpdatePR(ctx context.Context, pr *models.PullRequest) error
	GetPRsByReviewer(ctx context.Context, userID string) ([]*models.PullRequestShort, error)
	HasOpenPRs(ctx context.Context, userID string) (bool, error)
	GetOpenPRsWithReviewersFromTeam(ctx context.Context, teamName string) ([]*models.PullRequest, error)
}

type StatsRepository interface {
	GetUserStats(ctx context.Context) ([]*models.UserStats, error)
}
