package dto

import (
	"time"

	"testAvito/internal/domain/models"
)

type CreatePullRequestRequest struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
}

type MergePullRequestRequest struct {
	PullRequestID string `json:"pull_request_id"`
}

type ReassignReviewerRequest struct {
	PullRequestID string `json:"pull_request_id"`
	OldUserID     string `json:"old_user_id"`
}

type PullRequestResponse struct {
	PR PullRequestDTO `json:"pr"`
}

type PullRequestDTO struct {
	PullRequestID     string     `json:"pull_request_id"`
	PullRequestName   string     `json:"pull_request_name"`
	AuthorID          string     `json:"author_id"`
	Status            string     `json:"status"`
	AssignedReviewers []string   `json:"assigned_reviewers"`
	CreatedAt         *time.Time `json:"createdAt,omitempty"`
	MergedAt          *time.Time `json:"mergedAt,omitempty"`
}

type PullRequestShortDTO struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
	Status          string `json:"status"`
}

type ReassignReviewerResponse struct {
	PR         PullRequestDTO `json:"pr"`
	ReplacedBy string         `json:"replaced_by"`
}

func PullRequestToDTO(pr *models.PullRequest) PullRequestDTO {
	return PullRequestDTO{
		PullRequestID:     pr.PullRequestID(),
		PullRequestName:   pr.PullRequestName(),
		AuthorID:          pr.AuthorID(),
		Status:            string(pr.Status()),
		AssignedReviewers: pr.AssignedReviewers(),
		CreatedAt:         pr.CreatedAt(),
		MergedAt:          pr.MergedAt(),
	}
}

func PullRequestShortToDTO(pr *models.PullRequestShort) PullRequestShortDTO {
	return PullRequestShortDTO{
		PullRequestID:   pr.PullRequestID(),
		PullRequestName: pr.PullRequestName(),
		AuthorID:        pr.AuthorID(),
		Status:          string(pr.Status()),
	}
}
