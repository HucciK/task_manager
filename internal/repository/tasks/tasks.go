package tasks

import (
	"context"

	"task_manager/internal/core"
)

type Storage interface {
	CreateTask(ctx context.Context, create core.Task) (core.Task, error)
	GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error)
}

type Repository struct {
	storage Storage
}

func NewRepository(storage Storage) *Repository {
	return &Repository{storage: storage}
}

func (r *Repository) CreateTask(ctx context.Context, create core.Task) (core.Task, error) {
	return r.storage.CreateTask(ctx, create)
}

func (r *Repository) GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error) {
	return r.storage.GetTasks(ctx, params)
}
