package handlers

import (
	"encoding/json"
	"net/http"

	httpdto "testAvito/internal/transport/http/dto"
	httperrors "testAvito/internal/transport/http/errors"
)

func (h *HandlerFacade) CreatePullRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req httpdto.CreatePullRequestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "invalid request body")
		return
	}

	if req.PullRequestID == "" || req.PullRequestName == "" || req.AuthorID == "" {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "pull_request_id, pull_request_name, and author_id are required")
		return
	}

	pr, err := h.pullRequestService.CreatePR(r.Context(), req.PullRequestID, req.PullRequestName, req.AuthorID)
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	response := httpdto.PullRequestResponse{
		PR: httpdto.PullRequestToDTO(pr),
	}

	h.writeJSON(w, http.StatusCreated, response)
}

func (h *HandlerFacade) MergePullRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req httpdto.MergePullRequestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "invalid request body")
		return
	}

	if req.PullRequestID == "" {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "pull_request_id is required")
		return
	}

	pr, err := h.pullRequestService.MergePR(r.Context(), req.PullRequestID)
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	response := httpdto.PullRequestResponse{
		PR: httpdto.PullRequestToDTO(pr),
	}

	h.writeJSON(w, http.StatusOK, response)
}

func (h *HandlerFacade) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req httpdto.ReassignReviewerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "invalid request body")
		return
	}

	if req.PullRequestID == "" || req.OldUserID == "" {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "pull_request_id and old_user_id are required")
		return
	}

	pr, replacedBy, err := h.pullRequestService.ReassignReviewer(r.Context(), req.PullRequestID, req.OldUserID)
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	response := httpdto.ReassignReviewerResponse{
		PR:         httpdto.PullRequestToDTO(pr),
		ReplacedBy: replacedBy,
	}

	h.writeJSON(w, http.StatusOK, response)
}
