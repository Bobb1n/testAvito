package errors

import (
	"errors"
	"net/http"

	httperrors "testAvito/internal/transport/http/errors"
)

func ToHTTPError(err error) httperrors.HTTPError {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, ErrPRMerged):
		return httperrors.NewHTTPError(err, http.StatusConflict, httperrors.ErrorCodePRMerged, "cannot reassign on merged PR")
	case errors.Is(err, ErrNotAssigned):
		return httperrors.NewHTTPError(err, http.StatusConflict, httperrors.ErrorCodeNotAssigned, "reviewer is not assigned to this PR")
	case errors.Is(err, ErrNoCandidate):
		return httperrors.NewHTTPError(err, http.StatusConflict, httperrors.ErrorCodeNoCandidate, "no active replacement candidate in team")
	case errors.Is(err, ErrCannotChangeMergedPR):
		return httperrors.NewHTTPError(err, http.StatusConflict, httperrors.ErrorCodePRMerged, "cannot reassign on merged PR")
	case errors.Is(err, ErrUserHasOpenPR):
		return httperrors.NewHTTPError(err, http.StatusConflict, httperrors.ErrorCodeUserHasOpenPR, "user has open pull requests, cannot change team")
	default:
		return nil
	}
}

