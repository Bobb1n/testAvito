package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"testAvito/internal/domain/models"
	httpdto "testAvito/internal/transport/http/dto"
	httperrors "testAvito/internal/transport/http/errors"
)

func (h *HandlerFacade) CreateTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req httpdto.CreateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "invalid request body")
		return
	}

	if req.TeamName == "" {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "team_name is required")
		return
	}
	if req.Members == nil {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "members is required")
		return
	}
	for i, member := range req.Members {
		if member.UserID == "" {
			h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, fmt.Sprintf("members[%d].user_id is required", i))
			return
		}
		if member.Username == "" {
			h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, fmt.Sprintf("members[%d].username is required", i))
			return
		}
	}

	members := make([]models.TeamMember, 0, len(req.Members))
	for _, m := range req.Members {
		members = append(members, models.NewTeamMember(m.UserID, m.Username, m.IsActive))
	}
	team := models.NewTeam(req.TeamName, members)

	createdTeam, err := h.teamService.CreateTeam(r.Context(), team)
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	response := httpdto.TeamResponse{
		Team: httpdto.TeamToDTO(createdTeam),
	}

	h.writeJSON(w, http.StatusCreated, response)
}

func (h *HandlerFacade) GetTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "team_name parameter is required")
		return
	}

	team, err := h.teamService.GetTeam(r.Context(), teamName)
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	teamDTO := httpdto.TeamToDTO(team)

	h.writeJSON(w, http.StatusOK, teamDTO)
}

func (h *HandlerFacade) UpdateTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req httpdto.CreateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "invalid request body")
		return
	}

	if req.TeamName == "" {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "team_name is required")
		return
	}
	if req.Members == nil {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "members is required")
		return
	}
	for i, member := range req.Members {
		if member.UserID == "" {
			h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, fmt.Sprintf("members[%d].user_id is required", i))
			return
		}
		if member.Username == "" {
			h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, fmt.Sprintf("members[%d].username is required", i))
			return
		}
	}

	userIDs := make(map[string]bool)
	for _, m := range req.Members {
		if userIDs[m.UserID] {
			h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "duplicate user_id in members")
			return
		}
		userIDs[m.UserID] = true
	}

	members := make([]models.TeamMember, 0, len(req.Members))
	for _, m := range req.Members {
		members = append(members, models.NewTeamMember(m.UserID, m.Username, m.IsActive))
	}
	team := models.NewTeam(req.TeamName, members)

	updatedTeam, err := h.teamService.UpdateTeam(r.Context(), team)
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	response := httpdto.TeamResponse{
		Team: httpdto.TeamToDTO(updatedTeam),
	}

	h.writeJSON(w, http.StatusOK, response)
}

func (h *HandlerFacade) DeactivateTeamUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req httpdto.DeactivateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "invalid request body")
		return
	}

	if req.TeamName == "" {
		h.writeError(w, http.StatusBadRequest, httperrors.ErrorCodeBadRequest, "team_name is required")
		return
	}

	deactivatedUsers, err := h.userService.DeactivateTeamUsers(r.Context(), req.TeamName)
	if err != nil {
		h.handleServiceError(r.Context(), w, err)
		return
	}

	userDTOs := make([]httpdto.UserDTO, 0, len(deactivatedUsers))
	for _, user := range deactivatedUsers {
		userDTOs = append(userDTOs, httpdto.UserToDTO(user))
	}

	response := httpdto.DeactivateTeamResponse{
		TeamName: req.TeamName,
		Users:    userDTOs,
	}

	h.writeJSON(w, http.StatusOK, response)
}
