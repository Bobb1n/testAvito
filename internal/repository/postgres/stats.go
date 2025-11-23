package postgres

import (
	"context"
	"fmt"

	"testAvito/internal/domain/models"
	"testAvito/internal/repository"
	"testAvito/internal/repository/errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type statsRepository struct {
	pool *pgxpool.Pool
}

func NewStatsRepository(pool *pgxpool.Pool) repository.StatsRepository {
	return &statsRepository{
		pool: pool,
	}
}

func (r *statsRepository) GetUserStats(ctx context.Context) ([]*models.UserStats, error) {
	query := `SELECT 
		u.user_id,
		u.username,
		u.team_name,
		u.is_active,
		COUNT(DISTINCT pr_author.pull_request_id) as total_prs_authored,
		COUNT(DISTINCT pr_reviewer.pull_request_id) as total_reviews_assigned,
		COUNT(DISTINCT CASE 
			WHEN pr_reviewer.status = 'OPEN' 
			THEN pr_reviewer.pull_request_id 
		END) as active_reviews
	FROM users u
	LEFT JOIN pull_requests pr_author ON u.user_id = pr_author.author_id
	LEFT JOIN pull_requests pr_reviewer ON u.user_id = ANY(pr_reviewer.assigned_reviewers)
	GROUP BY u.user_id, u.username, u.team_name, u.is_active
	ORDER BY total_reviews_assigned DESC, total_prs_authored DESC, u.user_id ASC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, errors.HandleDBError(err)
	}
	defer rows.Close()

	var stats []*models.UserStats
	for rows.Next() {
		var userID, username, teamName string
		var isActive bool
		var totalPRsAuthored, totalReviewsAssigned, activeReviews int

		if err := rows.Scan(
			&userID,
			&username,
			&teamName,
			&isActive,
			&totalPRsAuthored,
			&totalReviewsAssigned,
			&activeReviews,
		); err != nil {
			return nil, fmt.Errorf("failed to scan user stats: %w", err)
		}

		stat := models.NewUserStats(
			userID,
			username,
			teamName,
			isActive,
			totalPRsAuthored,
			totalReviewsAssigned,
			activeReviews,
		)
		stats = append(stats, stat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating user stats: %w", err)
	}

	return stats, nil
}
