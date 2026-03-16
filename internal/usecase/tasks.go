package usecase

import (
	"context"
	"errors"
	"task_manager/internal/core"
)

type TasksService interface {
	CreateTask(ctx context.Context, create core.TaskCreate) (core.Task, error)
	GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error)
	EditTask(ctx context.Context, edit core.TaskEdit) (core.Task, error)
	GetTaskHistory(ctx context.Context, id uint64) ([]core.TaskHistory, error)
}

type TeamsProvider interface {
	GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error)
}

type TasksUsecase struct {
	tasks TasksService
	teams TeamsProvider
}

func NewTasksUsecase(tasks TasksService, teams TeamsProvider) *TasksUsecase {
	return &TasksUsecase{
		tasks: tasks,
		teams: teams,
	}
}

func (uc *TasksUsecase) CreateTask(ctx context.Context, create core.TaskCreate) (core.Task, error) {
	creator, err := uc.teams.GetMember(ctx, create.TeamID, create.CreatorID)
	if err != nil {
		return core.Task{}, err
	}
	if !creator.CanCreateTask() {
		return core.Task{}, errors.New("cant't create task") // todo error
	}
	_, err = uc.teams.GetMember(ctx, create.TeamID, create.AssigneeID)
	if err != nil {
		return core.Task{}, err
	}
	return uc.tasks.CreateTask(ctx, create)
}

func (uc *TasksUsecase) GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error) {
	return uc.tasks.GetTasks(ctx, params)
}

func (uc *TasksUsecase) EditTask(ctx context.Context, edit core.TaskEdit) (core.Task, error) {
	return uc.tasks.EditTask(ctx, edit)
}

func (uc *TasksUsecase) GetTaskHistory(ctx context.Context, id uint64) ([]core.TaskHistory, error) {
	return uc.tasks.GetTaskHistory(ctx, id)
}
