package service

import (
	"context"
	"fmt"

	"testAvito/internal/domain/models"
	"testAvito/internal/repository"
	repositoryerrors "testAvito/internal/repository/errors"
	"testAvito/internal/usecase"

	"go.uber.org/zap"
)

type UserService struct {
	userRepo        repository.UserRepository
	pullRequestRepo repository.PullRequestRepository
}

func NewUserService(
	userRepo repository.UserRepository,
	pullRequestRepo repository.PullRequestRepository,
) usecase.UserService {
	return &UserService{
		userRepo:        userRepo,
		pullRequestRepo: pullRequestRepo,
	}
}

func (s *UserService) SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	user, err := s.userRepo.SetUserActive(ctx, userID, isActive)
	if err != nil {
		return nil, fmt.Errorf("failed to set user active: %w", err)
	}

	return user, nil
}

func (s *UserService) GetUserReviews(ctx context.Context, userID string) ([]*models.PullRequestShort, error) {
	_, err := s.userRepo.GetUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	prs, err := s.pullRequestRepo.GetPRsByReviewer(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get PRs by reviewer: %w", err)
	}

	return prs, nil
}

func (s *UserService) DeactivateTeamUsers(ctx context.Context, teamName string) ([]*models.User, error) {
	teamUsers, err := s.userRepo.GetTeamUsers(ctx, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get team users: %w", err)
	}
	if len(teamUsers) == 0 {
		return nil, fmt.Errorf("team %s: %w", teamName, repositoryerrors.ErrTeamNotFound)
	}

	deactivatingUserIDs := make(map[string]bool, len(teamUsers))
	for _, user := range teamUsers {
		deactivatingUserIDs[user.UserID()] = true
	}

	openPRs, err := s.pullRequestRepo.GetOpenPRsWithReviewersFromTeam(ctx, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to get open PRs: %w", err)
	}

	var reassignmentErrors int
	for _, pr := range openPRs {
		if err := s.reassignReviewersForPR(ctx, pr, deactivatingUserIDs, teamName); err != nil {
			zap.L().Error("failed to reassign reviewers for PR",
				zap.String("pr_id", pr.PullRequestID()),
				zap.String("team", teamName),
				zap.Error(err))
			reassignmentErrors++
		}
	}

	if reassignmentErrors > 0 {
		zap.L().Warn("some PR reassignments failed during team deactivation",
			zap.String("team", teamName),
			zap.Int("failed_count", reassignmentErrors),
			zap.Int("total_prs", len(openPRs)))
	}

	deactivatedUsers, err := s.userRepo.DeactivateTeamUsers(ctx, teamName)
	if err != nil {
		return nil, fmt.Errorf("failed to deactivate team users: %w", err)
	}

	return deactivatedUsers, nil
}

func (s *UserService) reassignReviewersForPR(
	ctx context.Context,
	pr *models.PullRequest,
	deactivatingUserIDs map[string]bool,
	teamName string,
) error {
	assignedReviewers := pr.AssignedReviewers()
	authorID := pr.AuthorID()

	if !s.needsReassignment(assignedReviewers, deactivatingUserIDs) {
		return nil
	}

	author, err := s.userRepo.GetUser(ctx, authorID)
	if err != nil {
		return fmt.Errorf("failed to get PR author: %w", err)
	}

	availableCandidates := s.findAvailableCandidates(ctx, author, assignedReviewers, deactivatingUserIDs, teamName)
	newReviewers := s.buildNewReviewers(assignedReviewers, deactivatingUserIDs, availableCandidates)

	if len(newReviewers) > 2 {
		newReviewers = newReviewers[:2]
	}

	if err := pr.SetAssignedReviewers(newReviewers); err != nil {
		return fmt.Errorf("failed to set reviewers: %w", err)
	}

	if err := s.pullRequestRepo.UpdatePR(ctx, pr); err != nil {
		return fmt.Errorf("failed to update PR: %w", err)
	}

	return nil
}

func (s *UserService) needsReassignment(assignedReviewers []string, deactivatingUserIDs map[string]bool) bool {
	for _, reviewerID := range assignedReviewers {
		if deactivatingUserIDs[reviewerID] {
			return true
		}
	}
	return false
}

func (s *UserService) findAvailableCandidates(
	ctx context.Context,
	author *models.User,
	assignedReviewers []string,
	deactivatingUserIDs map[string]bool,
	teamName string,
) []*models.User {
	authorTeam := author.TeamName()
	authorID := author.UserID()

	if authorTeam == teamName {
		return nil
	}

	activeFromAuthorTeam, err := s.userRepo.GetActiveUsersByTeam(ctx, authorTeam, "")
	if err != nil {
		return nil
	}

	var candidates []*models.User
	for _, candidate := range activeFromAuthorTeam {
		if deactivatingUserIDs[candidate.UserID()] {
			continue
		}
		if candidate.UserID() == authorID {
			continue
		}
		if s.isAlreadyReviewer(candidate.UserID(), assignedReviewers) {
			continue
		}
		candidates = append(candidates, candidate)
	}

	return candidates
}

func (s *UserService) isAlreadyReviewer(userID string, assignedReviewers []string) bool {
	for _, reviewerID := range assignedReviewers {
		if userID == reviewerID {
			return true
		}
	}
	return false
}

func (s *UserService) buildNewReviewers(
	assignedReviewers []string,
	deactivatingUserIDs map[string]bool,
	availableCandidates []*models.User,
) []string {
	newReviewers := make([]string, 0, len(assignedReviewers))
	usedCandidates := make(map[string]bool)

	for _, reviewerID := range assignedReviewers {
		if deactivatingUserIDs[reviewerID] {
			var replacement *models.User
			for _, candidate := range availableCandidates {
				if !usedCandidates[candidate.UserID()] {
					replacement = candidate
					usedCandidates[candidate.UserID()] = true
					break
				}
			}

			if replacement != nil {
				newReviewers = append(newReviewers, replacement.UserID())
			}
		} else {
			newReviewers = append(newReviewers, reviewerID)
		}
	}

	return newReviewers
}
