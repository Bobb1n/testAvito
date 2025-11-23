package models

type UserStats struct {
	userID               string
	username             string
	teamName             string
	isActive             bool
	totalPRsAuthored     int
	totalReviewsAssigned int
	activeReviews        int
}

func NewUserStats(
	userID, username, teamName string,
	isActive bool,
	totalPRsAuthored, totalReviewsAssigned, activeReviews int,
) *UserStats {
	return &UserStats{
		userID:               userID,
		username:             username,
		teamName:             teamName,
		isActive:             isActive,
		totalPRsAuthored:     totalPRsAuthored,
		totalReviewsAssigned: totalReviewsAssigned,
		activeReviews:        activeReviews,
	}
}

func (s *UserStats) UserID() string            { return s.userID }
func (s *UserStats) Username() string          { return s.username }
func (s *UserStats) TeamName() string          { return s.teamName }
func (s *UserStats) IsActive() bool            { return s.isActive }
func (s *UserStats) TotalPRsAuthored() int     { return s.totalPRsAuthored }
func (s *UserStats) TotalReviewsAssigned() int { return s.totalReviewsAssigned }
func (s *UserStats) ActiveReviews() int        { return s.activeReviews }
