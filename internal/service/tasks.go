package service

import (
	"context"
	"errors"
	"task_manager/internal/core"
	"time"
)

type TasksRepository interface {
	CreateTask(ctx context.Context, create core.Task) (core.Task, error)
	GetTaskByID(ctx context.Context, id uint64) (core.Task, error)
	GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error)
	EditTask(ctx context.Context, task core.Task, history core.TaskHistory) (core.Task, error)
	GetTaskHistory(ctx context.Context, id uint64) ([]core.TaskHistory, error)
}
type TasksService struct {
	repo TasksRepository
}

func NewTasksService(repo TasksRepository) *TasksService {
	return &TasksService{
		repo: repo,
	}
}

func (s *TasksService) CreateTask(ctx context.Context, create core.TaskCreate) (core.Task, error) {
	task := core.Task{
		Status:      core.TaskStatusCreated,
		TeamID:      create.TeamID,
		AssigneeID:  create.AssigneeID,
		CreatorID:   create.CreatorID,
		Description: create.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	return s.repo.CreateTask(ctx, task)
}

func (s *TasksService) GetTaskByID(ctx context.Context, id uint64) (core.Task, error) {
	return s.repo.GetTaskByID(ctx, id)
}

func (s *TasksService) GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error) {
	return s.repo.GetTasks(ctx, params)
}

func (s *TasksService) EditTask(ctx context.Context, edit core.TaskEdit) (core.Task, error) {
	task, err := s.GetTaskByID(ctx, edit.TaskID)
	if err != nil {
		return core.Task{}, err
	}
	if task.AssigneeID != edit.EditorID {
		return core.Task{}, errors.New("can not edit task")
	}
	history := core.TaskHistory{
		TaskID:      task.ID,
		ChangedBy:   edit.EditorID,
		Status:      task.Status,
		Description: task.Description,
		CreatedAT:   time.Now(),
	}
	if edit.Status != nil {
		task.Status = *edit.Status
	}
	if edit.Description != nil {
		task.Description = *edit.Description
	}
	task.UpdatedAt = time.Now()
	return s.repo.EditTask(ctx, task, history)
}

func (s *TasksService) GetTaskHistory(ctx context.Context, id uint64) ([]core.TaskHistory, error) {
	return s.repo.GetTaskHistory(ctx, id)
}
