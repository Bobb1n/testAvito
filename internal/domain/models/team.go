package models

type TeamMember struct {
	userID   string
	username string
	isActive bool
}

func NewTeamMember(userID, username string, isActive bool) TeamMember {
	return TeamMember{
		userID:   userID,
		username: username,
		isActive: isActive,
	}
}

func (tm TeamMember) UserID() string   { return tm.userID }
func (tm TeamMember) Username() string { return tm.username }
func (tm TeamMember) IsActive() bool   { return tm.isActive }

type Team struct {
	teamName string
	members  []TeamMember
}

func NewTeam(teamName string, members []TeamMember) *Team {
	return &Team{
		teamName: teamName,
		members:  members,
	}
}

func (t *Team) TeamName() string      { return t.teamName }
func (t *Team) Members() []TeamMember { return t.members }
