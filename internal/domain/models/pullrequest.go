package models

import (
	"time"

	usecaseerrors "testAvito/internal/usecase/errors"
)

type PRStatus string

const (
	PRStatusOpen   PRStatus = "OPEN"
	PRStatusMerged PRStatus = "MERGED"
)

type PullRequest struct {
	pullRequestID     string
	pullRequestName   string
	authorID          string
	status            PRStatus
	assignedReviewers []string
	createdAt         *time.Time
	mergedAt          *time.Time
}

func NewPullRequest(
	pullRequestID, pullRequestName, authorID string,
	status PRStatus,
	assignedReviewers []string,
	createdAt, mergedAt *time.Time,
) *PullRequest {
	return &PullRequest{
		pullRequestID:     pullRequestID,
		pullRequestName:   pullRequestName,
		authorID:          authorID,
		status:            status,
		assignedReviewers: assignedReviewers,
		createdAt:         createdAt,
		mergedAt:          mergedAt,
	}
}

func (pr *PullRequest) PullRequestID() string   { return pr.pullRequestID }
func (pr *PullRequest) PullRequestName() string { return pr.pullRequestName }
func (pr *PullRequest) AuthorID() string        { return pr.authorID }
func (pr *PullRequest) Status() PRStatus        { return pr.status }
func (pr *PullRequest) AssignedReviewers() []string {
	result := make([]string, len(pr.assignedReviewers))
	copy(result, pr.assignedReviewers)
	return result
}
func (pr *PullRequest) CreatedAt() *time.Time { return pr.createdAt }
func (pr *PullRequest) MergedAt() *time.Time  { return pr.mergedAt }

func (pr *PullRequest) SetStatus(newStatus PRStatus) error {
	if pr.status == PRStatusMerged && newStatus != PRStatusMerged {
		return usecaseerrors.ErrCannotChangeMergedPR
	}
	pr.status = newStatus
	return nil
}

func (pr *PullRequest) Merge() error {
	if pr.status == PRStatusMerged {
		return nil
	}
	now := time.Now()
	pr.status = PRStatusMerged
	pr.mergedAt = &now
	return nil
}

func (pr *PullRequest) SetAssignedReviewers(reviewers []string) error {
	if pr.status == PRStatusMerged {
		return usecaseerrors.ErrCannotChangeMergedPR
	}
	pr.assignedReviewers = make([]string, len(reviewers))
	copy(pr.assignedReviewers, reviewers)
	return nil
}

type PullRequestShort struct {
	pullRequestID   string
	pullRequestName string
	authorID        string
	status          PRStatus
}

func NewPullRequestShort(pullRequestID, pullRequestName, authorID string, status PRStatus) *PullRequestShort {
	return &PullRequestShort{
		pullRequestID:   pullRequestID,
		pullRequestName: pullRequestName,
		authorID:        authorID,
		status:          status,
	}
}

func (prs *PullRequestShort) PullRequestID() string   { return prs.pullRequestID }
func (prs *PullRequestShort) PullRequestName() string { return prs.pullRequestName }
func (prs *PullRequestShort) AuthorID() string        { return prs.authorID }
func (prs *PullRequestShort) Status() PRStatus        { return prs.status }
