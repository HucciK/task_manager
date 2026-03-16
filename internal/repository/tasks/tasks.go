package tasks

import (
	"context"
	"errors"

	"task_manager/internal/core"
)

type Cache interface {
	GetByID(ctx context.Context, id uint64) (core.Task, error)
	Set(ctx context.Context, task core.Task) error
	Delete(ctx context.Context, id uint64) error
}

type Storage interface {
	CreateTask(ctx context.Context, create core.Task) (core.Task, error)
	GetTaskByID(ctx context.Context, id uint64) (core.Task, error)
	GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error)
	EditTask(ctx context.Context, task core.Task, history core.TaskHistory) (core.Task, error)
	GetTaskHistory(ctx context.Context, id uint64) ([]core.TaskHistory, error)
}

type Repository struct {
	cache   Cache
	storage Storage
}

func NewRepository(cache Cache, storage Storage) *Repository {
	return &Repository{cache: cache, storage: storage}
}

func (r *Repository) CreateTask(ctx context.Context, create core.Task) (core.Task, error) {
	return r.storage.CreateTask(ctx, create)
}

func (r *Repository) GetTaskByID(ctx context.Context, id uint64) (core.Task, error) {
	task, err := r.cache.GetByID(ctx, id)
	if err == nil {
		return task, nil
	}
	if !errors.Is(err, core.ErrNotFound) {
		return core.Task{}, err
	}
	task, err = r.storage.GetTaskByID(ctx, id)
	if err != nil {
		return core.Task{}, err
	}
	if err = r.cache.Set(ctx, task); err != nil {
		// todo warn
	}
	return task, nil
}

func (r *Repository) GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error) {
	return r.storage.GetTasks(ctx, params)
}

func (r *Repository) EditTask(ctx context.Context, task core.Task, history core.TaskHistory) (core.Task, error) {
	updated, err := r.storage.EditTask(ctx, task, history)
	if err != nil {
		return core.Task{}, err
	}
	if err = r.cache.Delete(ctx, task.ID); err != nil {
		// todo warn
	}
	return updated, nil
}

func (r *Repository) GetTaskHistory(ctx context.Context, id uint64) ([]core.TaskHistory, error) {
	return r.storage.GetTaskHistory(ctx, id)
}