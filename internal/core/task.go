package core

import "time"

type TaskStatus int

const (
	TaskStatusUnknown TaskStatus = iota
	TaskStatusCreated
	TaskStatusInProcess
	TaskStatusCompleted
)

func (s TaskStatus) String() string {
	switch s {
	case TaskStatusCreated:
		return "created"
	case TaskStatusInProcess:
		return "in_process"
	case TaskStatusCompleted:
		return "completed"
	default:
		return "unknown"
	}
}

func TaskStatusFromString(status string) TaskStatus {
	switch status {
	case "created":
		return TaskStatusCreated
	case "in_process":
		return TaskStatusInProcess
	case "completed":
		return TaskStatusCompleted
	default:
		return TaskStatusUnknown
	}
}

type Task struct {
	ID          uint64     `json:"id"`
	Status      TaskStatus `json:"status"`
	TeamID      uint64     `json:"team_id"`
	AssigneeID  uint64     `json:"assignee_id"`
	CreatorID   uint64     `json:"created_id"`
	Description string     `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type TaskHistory struct {
	ID          uint64     `json:"id"`
	TaskID      uint64     `json:"task_id"`
	ChangedBy   uint64     `json:"changed_by"`
	Status      TaskStatus `json:"status"`
	Description string     `json:"description"`
	CreatedAT   time.Time  `json:"created_at"`
}

type TaskCreate struct {
	TeamID      uint64 `json:"team_id"`
	AssigneeID  uint64 `json:"assignee_id"`
	CreatorID   uint64 `json:"creator_id"`
	Description string `json:"description"`
}

type GetTasksParams struct {
	TeamID     uint64 `json:"team_id"`
	AssigneeID uint64 `json:"assignee_id"`
	Page       uint32 `json:"page"`
	PageSize   uint32 `json:"page_size"`
}

type TaskEdit struct {
	TaskID      uint64      `json:"task_id"`
	EditorID    uint64      `json:"editor_id"`
	Status      *TaskStatus `json:"status,omitempty"`
	Description *string     `json:"description,omitempty"`
}
