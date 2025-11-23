package models

type User struct {
	userID   string
	username string
	teamName string
	isActive bool
}

func NewUser(userID, username, teamName string, isActive bool) *User {
	return &User{
		userID:   userID,
		username: username,
		teamName: teamName,
		isActive: isActive,
	}
}

func (u *User) UserID() string   { return u.userID }
func (u *User) Username() string { return u.username }
func (u *User) TeamName() string { return u.teamName }
func (u *User) IsActive() bool   { return u.isActive }

func (u *User) SetIsActive(isActive bool) {
	u.isActive = isActive
}
