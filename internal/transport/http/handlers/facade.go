package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	httperrors "testAvito/internal/transport/http/errors"
	"testAvito/internal/usecase"
	"testAvito/pkg/logger"

	"go.uber.org/zap"
)

type HandlerFacade struct {
	teamService        usecase.TeamService
	userService        usecase.UserService
	pullRequestService usecase.PullRequestService
	statsService       usecase.StatsService
	log                logger.Logger
}

func NewHandlerFacade(
	teamService usecase.TeamService,
	userService usecase.UserService,
	pullRequestService usecase.PullRequestService,
	statsService usecase.StatsService,
	log logger.Logger,
) *HandlerFacade {
	return &HandlerFacade{
		teamService:        teamService,
		userService:        userService,
		pullRequestService: pullRequestService,
		statsService:       statsService,
		log:                log,
	}
}

func (h *HandlerFacade) writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func (h *HandlerFacade) writeError(w http.ResponseWriter, statusCode int, code httperrors.ErrorCode, message string) {
	resp := httperrors.NewErrorResponse(code, message)
	h.writeJSON(w, statusCode, resp)
}

func (h *HandlerFacade) handleServiceError(ctx context.Context, w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	var httpErr httperrors.HTTPError
	if errors.As(err, &httpErr) {
		h.writeError(w, httpErr.StatusCode(), httpErr.Code(), httpErr.Message())
		return
	}

	if httpErr := repositoryerrors.ToHTTPError(err); httpErr != nil {
		h.writeError(w, httpErr.StatusCode(), httpErr.Code(), httpErr.Message())
		return
	}

	if httpErr := usecaseerrors.ToHTTPError(err); httpErr != nil {
		h.writeError(w, httpErr.StatusCode(), httpErr.Code(), httpErr.Message())
		return
	}

	h.log.Error(ctx, "unexpected error from service layer",
		zap.Error(err),
	)

	h.writeError(w, http.StatusInternalServerError, httperrors.ErrorCodeNotFound, "internal server error")
}
