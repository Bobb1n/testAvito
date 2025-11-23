package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"testAvito/internal/domain/models"
	"testAvito/internal/repository"
	repoerrors "testAvito/internal/repository/errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pullRequestRepository struct {
	pool *pgxpool.Pool
}

func NewPullRequestRepository(pool *pgxpool.Pool) repository.PullRequestRepository {
	return &pullRequestRepository{
		pool: pool,
	}
}

func (r *pullRequestRepository) CreatePR(ctx context.Context, pr *models.PullRequest) error {
	query := `INSERT INTO pull_requests 
			  (pull_request_id, pull_request_name, author_id, status, assigned_reviewers, created_at, merged_at)
			  VALUES ($1, $2, $3, $4, $5, $6, $7)`

	var mergedAt *time.Time
	if pr.MergedAt() != nil {
		mergedAt = pr.MergedAt()
	}

	var createdAt *time.Time
	if pr.CreatedAt() != nil {
		createdAt = pr.CreatedAt()
	}

	_, err := r.pool.Exec(ctx, query,
		pr.PullRequestID(),
		pr.PullRequestName(),
		pr.AuthorID(),
		pr.Status(),
		pr.AssignedReviewers(),
		createdAt,
		mergedAt,
	)

	if err != nil {
		return repoerrors.HandleDBError(err)
	}

	return nil
}

func (r *pullRequestRepository) GetPR(ctx context.Context, prID string) (*models.PullRequest, error) {
	query := `SELECT pull_request_id, pull_request_name, author_id, status, 
			  		 assigned_reviewers, created_at, merged_at
			  FROM pull_requests
			  WHERE pull_request_id = $1`

	var dbPRID, dbPRName, dbAuthorID string
	var dbStatus models.PRStatus
	var assignedReviewers []string
	var createdAt, mergedAt *time.Time

	err := r.pool.QueryRow(ctx, query, prID).Scan(
		&dbPRID,
		&dbPRName,
		&dbAuthorID,
		&dbStatus,
		&assignedReviewers,
		&createdAt,
		&mergedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repoerrors.ErrPRNotFound
		}
		return nil, repoerrors.HandleDBError(err)
	}

	return models.NewPullRequest(dbPRID, dbPRName, dbAuthorID, dbStatus, assignedReviewers, createdAt, mergedAt), nil
}

func (r *pullRequestRepository) PRExists(ctx context.Context, prID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id = $1)`

	var exists bool
	err := r.pool.QueryRow(ctx, query, prID).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check PR existence: %w", err)
	}

	return exists, nil
}

func (r *pullRequestRepository) UpdatePR(ctx context.Context, pr *models.PullRequest) error {
	query := `UPDATE pull_requests 
			  SET pull_request_name = $2,
			  	  author_id = $3,
			  	  status = $4,
			  	  assigned_reviewers = $5,
			  	  created_at = $6,
			  	  merged_at = $7
			  WHERE pull_request_id = $1`

	var mergedAt *time.Time
	if pr.MergedAt() != nil {
		mergedAt = pr.MergedAt()
	}

	var createdAt *time.Time
	if pr.CreatedAt() != nil {
		createdAt = pr.CreatedAt()
	}

	result, err := r.pool.Exec(ctx, query,
		pr.PullRequestID(),
		pr.PullRequestName(),
		pr.AuthorID(),
		pr.Status(),
		pr.AssignedReviewers(),
		createdAt,
		mergedAt,
	)

	if err != nil {
		return repoerrors.HandleDBError(err)
	}

	if result.RowsAffected() == 0 {
		return repoerrors.ErrPRNotFound
	}

	return nil
}

func (r *pullRequestRepository) GetPRsByReviewer(ctx context.Context, userID string) ([]*models.PullRequestShort, error) {
	query := `SELECT pull_request_id, pull_request_name, author_id, status
			  FROM pull_requests
			  WHERE assigned_reviewers @> ARRAY[$1]::text[]
			  ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, repoerrors.HandleDBError(err)
	}
	defer rows.Close()

	var prs []*models.PullRequestShort
	for rows.Next() {
		var dbPRID, dbPRName, dbAuthorID string
		var dbStatus models.PRStatus
		if err := rows.Scan(
			&dbPRID,
			&dbPRName,
			&dbAuthorID,
			&dbStatus,
		); err != nil {
			return nil, fmt.Errorf("failed to scan PR: %w", err)
		}
		prs = append(prs, models.NewPullRequestShort(dbPRID, dbPRName, dbAuthorID, dbStatus))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating PRs: %w", err)
	}

	return prs, nil
}

func (r *pullRequestRepository) HasOpenPRs(ctx context.Context, userID string) (bool, error) {
	query := `SELECT EXISTS(
		SELECT 1 FROM pull_requests 
		WHERE status = 'OPEN' 
		AND (author_id = $1 OR $1 = ANY(assigned_reviewers))
	)`

	var hasOpenPRs bool
	err := r.pool.QueryRow(ctx, query, userID).Scan(&hasOpenPRs)
	if err != nil {
		return false, fmt.Errorf("failed to check open PRs: %w", err)
	}

	return hasOpenPRs, nil
}

func (r *pullRequestRepository) GetOpenPRsWithReviewersFromTeam(ctx context.Context, teamName string) ([]*models.PullRequest, error) {
	query := `SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status, 
			  		 pr.assigned_reviewers, pr.created_at, pr.merged_at
			  FROM pull_requests pr
			  WHERE pr.status = 'OPEN'
			  AND EXISTS (
				  SELECT 1 FROM users u
				  WHERE u.team_name = $1
				  AND u.user_id = ANY(pr.assigned_reviewers)
			  )
			  ORDER BY pr.created_at DESC`

	rows, err := r.pool.Query(ctx, query, teamName)
	if err != nil {
		return nil, repoerrors.HandleDBError(err)
	}
	defer rows.Close()

	var prs []*models.PullRequest
	for rows.Next() {
		var dbPRID, dbPRName, dbAuthorID string
		var dbStatus models.PRStatus
		var dbReviewers []string
		var dbCreatedAt, dbMergedAt *time.Time

		if err := rows.Scan(
			&dbPRID,
			&dbPRName,
			&dbAuthorID,
			&dbStatus,
			&dbReviewers,
			&dbCreatedAt,
			&dbMergedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan PR: %w", err)
		}

		pr := models.NewPullRequest(
			dbPRID,
			dbPRName,
			dbAuthorID,
			dbStatus,
			dbReviewers,
			dbCreatedAt,
			dbMergedAt,
		)
		prs = append(prs, pr)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating PRs: %w", err)
	}

	return prs, nil
}
