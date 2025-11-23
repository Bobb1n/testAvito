package dto

type UserStatsDTO struct {
	UserID               string `json:"user_id"`
	Username             string `json:"username"`
	TeamName             string `json:"team_name"`
	IsActive             bool   `json:"is_active"`
	TotalPRsAuthored     int    `json:"total_prs_authored"`
	TotalReviewsAssigned int    `json:"total_reviews_assigned"`
	ActiveReviews        int    `json:"active_reviews"`
}

type StatsResponse struct {
	Users []UserStatsDTO `json:"users"`
}
