package dto

import (
	"testAvito/internal/domain/models"
)

type SetIsActiveRequest struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

type UserResponse struct {
	User UserDTO `json:"user"`
}

type UserDTO struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}

type GetReviewResponse struct {
	UserID       string                `json:"user_id"`
	PullRequests []PullRequestShortDTO `json:"pull_requests"`
}

func UserToDTO(user *models.User) UserDTO {
	return UserDTO{
		UserID:   user.UserID(),
		Username: user.Username(),
		TeamName: user.TeamName(),
		IsActive: user.IsActive(),
	}
}
