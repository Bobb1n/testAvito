package errors

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrTeamExists   = errors.New("team already exists")
	ErrTeamNotFound = errors.New("team not found")
	ErrPRExists     = errors.New("PR already exists")
	ErrPRNotFound   = errors.New("PR not found")
	ErrUserNotFound = errors.New("user not found")
	ErrNotFound     = errors.New("resource not found")
)

func HandleDBError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return fmt.Errorf("internal database error: %w", err)
	}

	switch pgErr.Code {
	case "23503":
		if pgErr.ConstraintName == "fk_users_team" {
			return ErrTeamNotFound
		}
		if pgErr.ConstraintName == "fk_pr_author" {
			return ErrUserNotFound
		}
		return ErrNotFound

	case "23505":
		switch pgErr.TableName {
		case "teams":
			return ErrTeamExists
		case "pull_requests":
			return ErrPRExists
		default:
			return ErrNotFound
		}

	default:
		return fmt.Errorf("internal database error: %w", err)
	}
}

func WrapError(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}
