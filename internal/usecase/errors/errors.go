package errors

import (
	"errors"
	"fmt"
)

var (
	ErrPRMerged             = errors.New("cannot change merged PR")
	ErrNotAssigned          = errors.New("reviewer is not assigned to this PR")
	ErrNoCandidate          = errors.New("no active replacement candidate in team")
	ErrCannotChangeMergedPR = errors.New("cannot change merged PR")
	ErrUserHasOpenPR        = errors.New("user has open pull requests, cannot change team")
)

func WrapError(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}
