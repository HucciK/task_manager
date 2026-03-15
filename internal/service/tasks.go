package service

import (
	"context"
	"task_manager/internal/core"
	"time"
)

type TasksRepository interface {
	CreateTask(ctx context.Context, create core.Task) (core.Task, error)
	GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error)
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
	}
	return s.repo.CreateTask(ctx, task)
}

func (s *TasksService) GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error) {
	return s.repo.GetTasks(ctx, params)
}
