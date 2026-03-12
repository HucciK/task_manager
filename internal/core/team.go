package core

import "time"

type Team struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TeamMember struct {
	ID       int64     `json:"id"`
	TeamID   int64     `json:"team_id"`
	UserID   int64     `json:"user_id"`
	Role     TeamRole  `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type TeamRole string

const (
	RoleOwner  TeamRole = "owner"
	RoleAdmin  TeamRole = "admin"
	RoleMember TeamRole = "member"
)

func (r TeamRole) CanInvite() bool {
	return r == RoleOwner || r == RoleAdmin
}

func (r TeamRole) CanManageTasks() bool {
	return r == RoleOwner || r == RoleAdmin || r == RoleMember
}

type TeamCreate struct {
	Name        string `json:"name" validate:"required,min=2"`
	Description string `json:"description"`
}

type TeamInvite struct {
	UserID int64    `json:"user_id" validate:"required"`
	Role   TeamRole `json:"role" validate:"required,oneof=admin member"`
}
