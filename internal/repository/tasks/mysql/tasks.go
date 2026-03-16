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

func (s *TaskStorage) GetTaskByID(ctx context.Context, id uint64) (core.Task, error) {
	var t core.Task
	err := s.db.QueryRowContext(ctx, `SELECT * FROM tasks WHERE id = ?`, id).
		Scan(&t.ID, &t.Status, &t.TeamID, &t.AssigneeID, &t.CreatorID, &t.Description, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return core.Task{}, err
	}
	return t, nil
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
		if err = rows.Scan(&t.ID, &t.Status, &t.TeamID, &t.AssigneeID, &t.CreatorID, &t.Description, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (s *TaskStorage) EditTask(ctx context.Context, task core.Task, history core.TaskHistory) (core.Task, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return core.Task{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE tasks SET status = ?, description = ?, updated_at = ? WHERE id = ?`, task.Status, task.Description, task.UpdatedAt, task.ID); err != nil {
		return core.Task{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO tasks_history(task_id, changed_by, status, description, created_at) VALUES (?, ?, ?, ?, ?)`,
		history.TaskID, history.ChangedBy, history.Status, history.Description, history.CreatedAT,
	); err != nil {
		return core.Task{}, err
	}
	return task, tx.Commit()
}

func (s *TaskStorage) GetTaskHistory(ctx context.Context, id uint64) ([]core.TaskHistory, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT * FROM tasks_history WHERE task_id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []core.TaskHistory
	for rows.Next() {
		var t core.TaskHistory
		if err := rows.Scan(&t.ID, &t.TaskID, &t.ChangedBy, &t.Status, &t.Description, &t.CreatedAT); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}
