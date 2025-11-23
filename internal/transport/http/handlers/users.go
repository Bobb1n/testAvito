package handlers

import (
	"encoding/json"
	"net/http"

	httpdto "testAvito/internal/transport/http/dto"
	httperrors "testAvito/internal/transport/http/errors"
)

func (h *HandlerFacade) SetUserActive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req httpdto.SetIsActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "invalid request body")
		return
	}

	if req.UserID == "" {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "user_id is required")
		return
	}

	user, err := h.userService.SetUserActive(r.Context(), req.UserID, req.IsActive)
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	response := httpdto.UserResponse{
		User: httpdto.UserToDTO(user),
	}

	h.writeJSON(w, http.StatusOK, response)
}

func (h *HandlerFacade) GetUserReviews(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "user_id parameter is required")
		return
	}

	prs, err := h.userService.GetUserReviews(r.Context(), userID)
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	prDTOs := make([]httpdto.PullRequestShortDTO, 0, len(prs))
	for _, pr := range prs {
		prDTOs = append(prDTOs, httpdto.PullRequestShortToDTO(pr))
	}

	response := httpdto.GetReviewResponse{
		UserID:       userID,
		PullRequests: prDTOs,
	}

	h.writeJSON(w, http.StatusOK, response)
}
