package mysql

import (
	"context"
	"database/sql"

	"task_manager/internal/core"
)

type TaskStorage struct {
	db *sql.DB
}

func NewTaskStorage(db *sql.DB) *TaskStorage {
	return &TaskStorage{db: db}
}

func (s *TaskStorage) CreateTask(ctx context.Context, create core.Task) (core.Task, error) {
	result, err := s.db.ExecContext(ctx,
		`INSERT INTO tasks (status, team_id, assignee_id, creator_id, description, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		create.Status, create.TeamID, create.AssigneeID, create.CreatorID, create.Description, create.CreatedAt,
	)
	if err != nil {
		return core.Task{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return core.Task{}, err
	}
	create.ID = uint64(id)
	return create, err
}

func (s *TaskStorage) GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error) {
	offset := (params.Page - 1) * params.PageSize
	rows, err := s.db.QueryContext(ctx,
		`SELECT * FROM tasks WHERE team_id = ? AND assignee_id = ? LIMIT ? OFFSET ?`,
		params.TeamID, params.AssigneeID, params.PageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []core.Task
	for rows.Next() {
		var t core.Task
		if err = rows.Scan(&t.ID, &t.Status, &t.TeamID, &t.AssigneeID, &t.CreatorID, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}
