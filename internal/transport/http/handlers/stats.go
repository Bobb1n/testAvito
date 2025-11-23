package handlers

import (
	"net/http"

	httpdto "testAvito/internal/transport/http/dto"
)

func (h *HandlerFacade) GetStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats, err := h.statsService.GetUserStats(r.Context())
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	response := httpdto.StatsResponse{
		Users: make([]httpdto.UserStatsDTO, 0, len(stats)),
	}

	for _, stat := range stats {
		response.Users = append(response.Users, httpdto.UserStatsDTO{
			UserID:               stat.UserID(),
			Username:             stat.Username(),
			TeamName:             stat.TeamName(),
			IsActive:             stat.IsActive(),
			TotalPRsAuthored:     stat.TotalPRsAuthored(),
			TotalReviewsAssigned: stat.TotalReviewsAssigned(),
			ActiveReviews:        stat.ActiveReviews(),
		})
	}

	h.writeJSON(w, http.StatusOK, response)
}
