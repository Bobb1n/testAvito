package errors

import (
	"errors"
	"net/http"

	repositoryerrors "testAvito/internal/repository/errors"
	usecaseerrors "testAvito/internal/usecase/errors"
)

func ToHTTPError(err error) HTTPError {
	if err == nil {
		return nil
	}

	var httpErr HTTPError
	if errors.As(err, &httpErr) {
		return httpErr
	}

	if httpErr := convertRepositoryError(err); httpErr != nil {
		return httpErr
	}

	if httpErr := convertUsecaseError(err); httpErr != nil {
		return httpErr
	}

	return nil
}

func convertRepositoryError(err error) HTTPError {
	switch {
	case errors.Is(err, repositoryerrors.ErrTeamExists):
		return NewHTTPError(err, http.StatusBadRequest, ErrorCodeTeamExists, "team_name already exists")
	case errors.Is(err, repositoryerrors.ErrTeamNotFound):
		return NewHTTPError(err, http.StatusNotFound, ErrorCodeNotFound, "resource not found")
	case errors.Is(err, repositoryerrors.ErrPRExists):
		return NewHTTPError(err, http.StatusConflict, ErrorCodePRExists, "PR id already exists")
	case errors.Is(err, repositoryerrors.ErrPRNotFound):
		return NewHTTPError(err, http.StatusNotFound, ErrorCodeNotFound, "resource not found")
	case errors.Is(err, repositoryerrors.ErrUserNotFound):
		return NewHTTPError(err, http.StatusNotFound, ErrorCodeNotFound, "resource not found")
	case errors.Is(err, repositoryerrors.ErrNotFound):
		return NewHTTPError(err, http.StatusNotFound, ErrorCodeNotFound, "resource not found")
	default:
		return nil
	}
}

func convertUsecaseError(err error) HTTPError {
	switch {
	case errors.Is(err, usecaseerrors.ErrPRMerged):
		return NewHTTPError(err, http.StatusConflict, ErrorCodePRMerged, "cannot reassign on merged PR")
	case errors.Is(err, usecaseerrors.ErrNotAssigned):
		return NewHTTPError(err, http.StatusConflict, ErrorCodeNotAssigned, "reviewer is not assigned to this PR")
	case errors.Is(err, usecaseerrors.ErrNoCandidate):
		return NewHTTPError(err, http.StatusConflict, ErrorCodeNoCandidate, "no active replacement candidate in team")
	case errors.Is(err, usecaseerrors.ErrCannotChangeMergedPR):
		return NewHTTPError(err, http.StatusConflict, ErrorCodePRMerged, "cannot reassign on merged PR")
	case errors.Is(err, usecaseerrors.ErrUserHasOpenPR):
		return NewHTTPError(err, http.StatusConflict, ErrorCodeUserHasOpenPR, "user has open pull requests, cannot change team")
	default:
		return nil
	}
}

