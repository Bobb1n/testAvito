package dto

import (
	"testAvito/internal/domain/models"
)

type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type CreateTeamRequest struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

type TeamResponse struct {
	Team TeamDTO `json:"team,omitempty"`
}

type TeamDTO struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

func TeamToDTO(team *models.Team) TeamDTO {
	teamDTO := TeamDTO{
		TeamName: team.TeamName(),
		Members:  make([]TeamMember, 0, len(team.Members())),
	}

	for _, m := range team.Members() {
		teamDTO.Members = append(teamDTO.Members, TeamMemberToDTO(m))
	}

	return teamDTO
}

func TeamMemberToDTO(m models.TeamMember) TeamMember {
	return TeamMember{
		UserID:   m.UserID(),
		Username: m.Username(),
		IsActive: m.IsActive(),
	}
}

type DeactivateTeamRequest struct {
	TeamName string `json:"team_name"`
}

type DeactivateTeamResponse struct {
	TeamName string    `json:"team_name"`
	Users    []UserDTO `json:"users"`
}
