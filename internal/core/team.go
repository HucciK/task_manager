package core

import (
	"errors"
	"time"
)

var (
	ErrCantInviteToTeam = errors.New("can't invite to team")
)

type Team struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	OwnerID   uint64    `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
}

type TeamMember struct {
	ID       uint64    `json:"id"`
	TeamID   uint64    `json:"team_id"`
	UserID   uint64    `json:"user_id"`
	Role     TeamRole  `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type TeamInvite struct {
	TeamID    uint64   `json:"team_id"`
	InviterID uint64   `json:"inviter_id"`
	InviteeID uint64   `json:"invitee_id"`
	Role      TeamRole `json:"role"`
}

type TeamOverview struct {
	Name      string
	Members   int
	TasksDone int
}

type TeamRole int

const (
	TeamRoleMember TeamRole = iota
	TeamRoleAdmin
	TeamRoleOwner
)

func (r TeamMember) CanInvite() bool {
	return r.Role == TeamRoleOwner || r.Role == TeamRoleAdmin
}

func (r TeamMember) CanCreateTask() bool {
	return r.Role == TeamRoleOwner || r.Role == TeamRoleAdmin || r.Role == TeamRoleMember
}
