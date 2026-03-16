package tasks

import "task_manager/internal/core"

type createTaskRequest struct {
	TeamID      uint64 `json:"team_id"`
	AssigneeID  uint64 `json:"assignee_id"`
	Description string `json:"description"`
}

type createTaskResponse struct {
	Success      bool       `json:"success"`
	Task         *core.Task `json:"task,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}
type getTasksResponse struct {
	Success      bool        `json:"success"`
	Tasks        []core.Task `json:"tasks,omitempty"`
	ErrorMessage string      `json:"error_message,omitempty"`
}

type editTaskRequest struct {
	Status      *core.TaskStatus `json:"status,omitempty"`
	Description *string          `json:"description,omitempty"`
}

type editTaskResponse struct {
	Success      bool       `json:"success"`
	Task         *core.Task `json:"task,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}

type taskHistoryResponse struct {
	Success      bool               `json:"success"`
	History      []core.TaskHistory `json:"tasks,omitempty"`
	ErrorMessage string             `json:"error_message,omitempty"`
}
