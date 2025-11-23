package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"testAvito/internal/domain/models"
	"testAvito/internal/repository"
	repositoryerrors "testAvito/internal/repository/errors"
	"testAvito/internal/usecase"
	usecaseerrors "testAvito/internal/usecase/errors"
)

type PullRequestService struct {
	prRepo   repository.PullRequestRepository
	teamRepo repository.TeamRepository
	userRepo repository.UserRepository
}

func NewPullRequestService(
	prRepo repository.PullRequestRepository,
	teamRepo repository.TeamRepository,
	userRepo repository.UserRepository,
) usecase.PullRequestService {
	return &PullRequestService{
		prRepo:   prRepo,
		teamRepo: teamRepo,
		userRepo: userRepo,
	}
}

func (s *PullRequestService) CreatePR(ctx context.Context, prID, prName, authorID string) (*models.PullRequest, error) {
	author, err := s.userRepo.GetUser(ctx, authorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get author: %w", err)
	}

	team, err := s.teamRepo.GetTeam(ctx, author.TeamName())
	if err != nil {
		return nil, fmt.Errorf("failed to get team: %w", err)
	}

	activeUsers, err := s.userRepo.GetActiveUsersByTeam(ctx, team.TeamName(), authorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active users: %w", err)
	}

	reviewers := s.selectReviewers(activeUsers, 2)

	now := time.Now()
	pr := models.NewPullRequest(
		prID,
		prName,
		authorID,
		models.PRStatusOpen,
		reviewers,
		&now,
		nil,
	)

	if err := s.prRepo.CreatePR(ctx, pr); err != nil {
		if errors.Is(err, repositoryerrors.ErrPRExists) {
			return nil, fmt.Errorf("PR %s: %w", prID, repositoryerrors.ErrPRExists)
		}
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	return pr, nil
}

func (s *PullRequestService) selectReviewers(users []*models.User, maxReviewers int) []string {
	if len(users) == 0 {
		return []string{}
	}

	shuffled := make([]*models.User, len(users))
	copy(shuffled, users)
	ShuffleUsers(shuffled)

	count := maxReviewers
	if len(shuffled) < maxReviewers {
		count = len(shuffled)
	}

	reviewers := make([]string, 0, count)
	for i := 0; i < count; i++ {
		reviewers = append(reviewers, shuffled[i].UserID())
	}

	return reviewers
}

func (s *PullRequestService) MergePR(ctx context.Context, prID string) (*models.PullRequest, error) {
	pr, err := s.prRepo.GetPR(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR: %w", err)
	}

	if pr.Status() == models.PRStatusMerged {
		return pr, nil
	}

	if err := pr.Merge(); err != nil {
		return nil, fmt.Errorf("failed to merge PR: %w", err)
	}

	if err := s.prRepo.UpdatePR(ctx, pr); err != nil {
		return nil, fmt.Errorf("failed to merge PR: %w", err)
	}

	return pr, nil
}

func (s *PullRequestService) isUserAssigned(reviewers []string, userID string) bool {
	for _, reviewerID := range reviewers {
		if reviewerID == userID {
			return true
		}
	}
	return false
}

func (s *PullRequestService) findAvailableCandidates(candidates []*models.User, authorID string, assignedReviewers []string) []*models.User {
	available := make([]*models.User, 0)
	for _, candidate := range candidates {
		if candidate.UserID() == authorID {
			continue
		}
		if !s.isUserAssigned(assignedReviewers, candidate.UserID()) {
			available = append(available, candidate)
		}
	}
	return available
}

func (s *PullRequestService) buildNewReviewersList(assignedReviewers []string, oldUserID, newUserID string) []string {
	newReviewers := make([]string, 0, len(assignedReviewers))
	for _, reviewerID := range assignedReviewers {
		if reviewerID == oldUserID {
			newReviewers = append(newReviewers, newUserID)
		} else {
			newReviewers = append(newReviewers, reviewerID)
		}
	}
	return newReviewers
}

func (s *PullRequestService) ReassignReviewer(ctx context.Context, prID, oldUserID string) (*models.PullRequest, string, error) {
	pr, err := s.prRepo.GetPR(ctx, prID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get PR: %w", err)
	}

	if pr.Status() == models.PRStatusMerged {
		return nil, "", fmt.Errorf("PR %s: %w", prID, usecaseerrors.ErrPRMerged)
	}

	assignedReviewers := pr.AssignedReviewers()
	if !s.isUserAssigned(assignedReviewers, oldUserID) {
		return nil, "", fmt.Errorf("user %s: %w", oldUserID, usecaseerrors.ErrNotAssigned)
	}

	oldUser, err := s.userRepo.GetUser(ctx, oldUserID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get user: %w", err)
	}

	candidates, err := s.userRepo.GetActiveUsersByTeam(ctx, oldUser.TeamName(), oldUserID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get active users: %w", err)
	}

	availableCandidates := s.findAvailableCandidates(candidates, pr.AuthorID(), assignedReviewers)
	if len(availableCandidates) == 0 {
		return nil, "", fmt.Errorf("team %s: %w", oldUser.TeamName(), usecaseerrors.ErrNoCandidate)
	}

	newReviewer := availableCandidates[GetRandomInt(len(availableCandidates))]

	newReviewers := s.buildNewReviewersList(assignedReviewers, oldUserID, newReviewer.UserID())
	if err := pr.SetAssignedReviewers(newReviewers); err != nil {
		return nil, "", fmt.Errorf("failed to set reviewers: %w", err)
	}

	if err := s.prRepo.UpdatePR(ctx, pr); err != nil {
		return nil, "", fmt.Errorf("failed to update PR: %w", err)
	}

	return pr, newReviewer.UserID(), nil
}
