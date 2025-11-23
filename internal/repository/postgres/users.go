package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"testAvito/internal/domain/models"
	"testAvito/internal/repository"
	repoerrors "testAvito/internal/repository/errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) repository.UserRepository {
	return &userRepository{
		pool: pool,
	}
}

func (r *userRepository) CreateOrUpdateUser(ctx context.Context, user *models.User) error {
	query := `INSERT INTO users (user_id, username, team_name, is_active)
			  VALUES ($1, $2, $3, $4)
			  ON CONFLICT (user_id) 
			  DO UPDATE SET 
			  	username = EXCLUDED.username,
			  	team_name = EXCLUDED.team_name,
			  	is_active = EXCLUDED.is_active`

	_, err := r.pool.Exec(ctx, query, user.UserID(), user.Username(), user.TeamName(), user.IsActive())
	if err != nil {
		return repoerrors.HandleDBError(err)
	}

	return nil
}

func (r *userRepository) GetUser(ctx context.Context, userID string) (*models.User, error) {
	query := `SELECT user_id, username, team_name, is_active 
			  FROM users 
			  WHERE user_id = $1`

	var dbUserID, dbUsername, dbTeamName string
	var dbIsActive bool

	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&dbUserID,
		&dbUsername,
		&dbTeamName,
		&dbIsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repoerrors.ErrUserNotFound
		}
		return nil, repoerrors.HandleDBError(err)
	}

	return models.NewUser(dbUserID, dbUsername, dbTeamName, dbIsActive), nil
}

func (r *userRepository) GetActiveUsersByTeam(ctx context.Context, teamName string, excludeUserID string) ([]*models.User, error) {
	query := `SELECT user_id, username, team_name, is_active
			  FROM users
			  WHERE team_name = $1 
			  	AND is_active = true
			  	AND user_id != $2
			  ORDER BY user_id`

	rows, err := r.pool.Query(ctx, query, teamName, excludeUserID)
	if err != nil {
		return nil, repoerrors.HandleDBError(err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var dbUserID, dbUsername, dbTeamName string
		var dbIsActive bool
		if err := rows.Scan(&dbUserID, &dbUsername, &dbTeamName, &dbIsActive); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, models.NewUser(dbUserID, dbUsername, dbTeamName, dbIsActive))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}

func (r *userRepository) SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	query := `UPDATE users 
			  SET is_active = $1 
			  WHERE user_id = $2
			  RETURNING user_id, username, team_name, is_active`

	var dbUserID, dbUsername, dbTeamName string
	var dbIsActive bool

	err := r.pool.QueryRow(ctx, query, isActive, userID).Scan(
		&dbUserID,
		&dbUsername,
		&dbTeamName,
		&dbIsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repoerrors.ErrUserNotFound
		}
		return nil, repoerrors.HandleDBError(err)
	}

	return models.NewUser(dbUserID, dbUsername, dbTeamName, dbIsActive), nil
}

func (r *userRepository) GetUserCurrentTeam(ctx context.Context, userID string) (string, error) {
	query := `SELECT team_name FROM users WHERE user_id = $1`

	var teamName string
	err := r.pool.QueryRow(ctx, query, userID).Scan(&teamName)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", repoerrors.HandleDBError(err)
	}

	return teamName, nil
}

func (r *userRepository) scanUsersFromRows(rows pgx.Rows) ([]*models.User, error) {
	var users []*models.User
	for rows.Next() {
		var dbUserID, dbUsername, dbTeamName string
		var dbIsActive bool
		if err := rows.Scan(&dbUserID, &dbUsername, &dbTeamName, &dbIsActive); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, models.NewUser(dbUserID, dbUsername, dbTeamName, dbIsActive))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}

func (r *userRepository) GetTeamUsers(ctx context.Context, teamName string) ([]*models.User, error) {
	query := `SELECT user_id, username, team_name, is_active
			  FROM users
			  WHERE team_name = $1
			  ORDER BY user_id`

	rows, err := r.pool.Query(ctx, query, teamName)
	if err != nil {
		return nil, repoerrors.HandleDBError(err)
	}
	defer rows.Close()

	return r.scanUsersFromRows(rows)
}

func (r *userRepository) DeactivateTeamUsers(ctx context.Context, teamName string) ([]*models.User, error) {
	query := `UPDATE users 
			  SET is_active = false 
			  WHERE team_name = $1
			  RETURNING user_id, username, team_name, is_active`

	rows, err := r.pool.Query(ctx, query, teamName)
	if err != nil {
		return nil, repoerrors.HandleDBError(err)
	}
	defer rows.Close()

	users, err := r.scanUsersFromRows(rows)
	if err != nil {
		return nil, err
	}

	sort.Slice(users, func(i, j int) bool {
		return users[i].UserID() < users[j].UserID()
	})

	return users, nil
}
