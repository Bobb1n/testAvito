package postgres

import (
	"context"
	"errors"
	"fmt"

	"testAvito/internal/domain/models"
	"testAvito/internal/repository"
	repoerrors "testAvito/internal/repository/errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type teamRepository struct {
	pool *pgxpool.Pool
}

func NewTeamRepository(pool *pgxpool.Pool) repository.TeamRepository {
	return &teamRepository{
		pool: pool,
	}
}

func (r *teamRepository) CreateTeam(ctx context.Context, team *models.Team) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			zap.L().Error("Failed to rollback transaction", zap.Error(err))
		}
	}()

	var exists bool
	err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", team.TeamName()).Scan(&exists)
	if err != nil {
		return repoerrors.HandleDBError(err)
	}
	if exists {
		return repoerrors.ErrTeamExists
	}

	_, err = tx.Exec(ctx, "INSERT INTO teams (team_name) VALUES ($1)", team.TeamName())
	if err != nil {
		return repoerrors.HandleDBError(err)
	}

	userQuery := `INSERT INTO users (user_id, username, team_name, is_active)
				  VALUES ($1, $2, $3, $4)
				  ON CONFLICT (user_id) 
				  DO UPDATE SET 
				  	username = EXCLUDED.username,
				  	team_name = EXCLUDED.team_name,
				  	is_active = EXCLUDED.is_active`

	for _, member := range team.Members() {
		_, err = tx.Exec(ctx, userQuery, member.UserID(), member.Username(), team.TeamName(), member.IsActive())
		if err != nil {
			return repoerrors.HandleDBError(err)
		}
	}

	return tx.Commit(ctx)
}

func (r *teamRepository) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	exists, err := r.TeamExists(ctx, teamName)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, repoerrors.ErrTeamNotFound
	}

	query := `SELECT user_id, username, is_active 
			  FROM users 
			  WHERE team_name = $1
			  ORDER BY user_id`

	rows, err := r.pool.Query(ctx, query, teamName)
	if err != nil {
		return nil, repoerrors.HandleDBError(err)
	}
	defer rows.Close()

	var members []models.TeamMember
	for rows.Next() {
		var dbUserID, dbUsername string
		var dbIsActive bool
		if err := rows.Scan(&dbUserID, &dbUsername, &dbIsActive); err != nil {
			return nil, fmt.Errorf("failed to scan team member: %w", err)
		}
		members = append(members, models.NewTeamMember(dbUserID, dbUsername, dbIsActive))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating team members: %w", err)
	}

	return models.NewTeam(teamName, members), nil
}

func (r *teamRepository) TeamExists(ctx context.Context, teamName string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)`

	var exists bool
	err := r.pool.QueryRow(ctx, query, teamName).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check team existence: %w", err)
	}

	return exists, nil
}

func (r *teamRepository) UpdateTeam(ctx context.Context, team *models.Team) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			zap.L().Error("Failed to rollback transaction", zap.Error(err))
		}
	}()

	var exists bool
	err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", team.TeamName()).Scan(&exists)
	if err != nil {
		return repoerrors.HandleDBError(err)
	}
	if !exists {
		return repoerrors.ErrTeamNotFound
	}

	userQuery := `INSERT INTO users (user_id, username, team_name, is_active)
				  VALUES ($1, $2, $3, $4)
				  ON CONFLICT (user_id) 
				  DO UPDATE SET 
				  	username = EXCLUDED.username,
				  	team_name = EXCLUDED.team_name,
				  	is_active = CASE 
				  		WHEN users.team_name != EXCLUDED.team_name THEN users.is_active
				  		ELSE EXCLUDED.is_active
				  	END`

	for _, member := range team.Members() {
		_, err = tx.Exec(ctx, userQuery, member.UserID(), member.Username(), team.TeamName(), member.IsActive())
		if err != nil {
			return repoerrors.HandleDBError(err)
		}
	}

	return tx.Commit(ctx)
}
