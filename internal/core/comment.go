package core

import "time"

type Comment struct {
	ID        int64     `json:"id"`
	TaskID    int64     `json:"task_id"`
	UserID    int64     `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CommentCreate struct {
	TaskID  int64  `json:"task_id" validate:"required"`
	Content string `json:"content" validate:"required,min=1"`
}
