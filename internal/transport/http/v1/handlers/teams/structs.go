package teams

import "task_manager/internal/core"

type createTeamRequest struct {
	Name string `json:"name"`
}

type createTeamResponse struct {
	Success      bool       `json:"success"`
	Team         *core.Team `json:"team,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}

type getTeamsResponse struct {
	Success      bool        `json:"success"`
	Teams        []core.Team `json:"teams,omitempty"`
	ErrorMessage string      `json:"error_message,omitempty"`
}

type inviteRequest struct {
	UserID int64         `json:"user_id"`
	Role   core.TeamRole `json:"role"`
}

type inviteResponse struct {
	Success      bool   `json:"success"`
	ErrorMessage string `json:"error_message,omitempty"`
}
