package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"task_manager/internal/core"
	"task_manager/internal/service"
	mock_service "task_manager/internal/service/mocks"
)

func TestTasksService_CreateTask(t *testing.T) {
	create := core.TaskCreate{TeamID: 1, AssigneeID: 2, CreatorID: 3, Description: "do something"}

	tests := []struct {
		name      string
		setup     func(repo *mock_service.MockTasksRepository)
		expectErr bool
	}{
		{
			name: "success",
			setup: func(repo *mock_service.MockTasksRepository) {
				repo.EXPECT().CreateTask(gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, t core.Task) (core.Task, error) {
						t.ID = 99
						return t, nil
					},
				)
			},
		},
		{
			name: "repo error",
			setup: func(repo *mock_service.MockTasksRepository) {
				repo.EXPECT().CreateTask(gomock.Any(), gomock.Any()).Return(core.Task{}, errors.New("db error"))
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := mock_service.NewMockTasksRepository(ctrl)
			tt.setup(repo)

			svc := service.NewTasksService(repo)
			task, err := svc.CreateTask(context.Background(), create)
			if tt.expectErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, uint64(99), task.ID)
			assert.Equal(t, core.TaskStatusCreated, task.Status)
			assert.Equal(t, create.Description, task.Description)
		})
	}
}

func TestTasksService_EditTask(t *testing.T) {
	existingTask := core.Task{ID: 1, TeamID: 1, AssigneeID: 5, CreatorID: 3, Status: core.TaskStatusCreated, Description: "old"}
	newStatus := core.TaskStatusInProcess
	newDesc := "updated"

	tests := []struct {
		name      string
		edit      core.TaskEdit
		setup     func(repo *mock_service.MockTasksRepository)
		expectErr string
		check     func(t *testing.T, task core.Task)
	}{
		{
			name: "success - change status",
			edit: core.TaskEdit{TaskID: 1, EditorID: 5, Status: &newStatus},
			setup: func(repo *mock_service.MockTasksRepository) {
				repo.EXPECT().GetTaskByID(gomock.Any(), uint64(1)).Return(existingTask, nil)
				repo.EXPECT().EditTask(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, t core.Task, _ core.TaskHistory) (core.Task, error) {
						return t, nil
					},
				)
			},
			check: func(t *testing.T, task core.Task) {
				assert.Equal(t, core.TaskStatusInProcess, task.Status)
				assert.Equal(t, "old", task.Description)
			},
		},
		{
			name: "success - change description only",
			edit: core.TaskEdit{TaskID: 1, EditorID: 5, Description: &newDesc},
			setup: func(repo *mock_service.MockTasksRepository) {
				repo.EXPECT().GetTaskByID(gomock.Any(), uint64(1)).Return(existingTask, nil)
				repo.EXPECT().EditTask(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, t core.Task, _ core.TaskHistory) (core.Task, error) {
						return t, nil
					},
				)
			},
			check: func(t *testing.T, task core.Task) {
				assert.Equal(t, core.TaskStatusCreated, task.Status)
				assert.Equal(t, "updated", task.Description)
			},
		},
		{
			name: "task not found",
			edit: core.TaskEdit{TaskID: 1, EditorID: 5},
			setup: func(repo *mock_service.MockTasksRepository) {
				repo.EXPECT().GetTaskByID(gomock.Any(), uint64(1)).Return(core.Task{}, core.ErrNotFound)
			},
			expectErr: core.ErrNotFound.Error(),
		},
		{
			name: "editor is not assignee",
			edit: core.TaskEdit{TaskID: 1, EditorID: 99},
			setup: func(repo *mock_service.MockTasksRepository) {
				repo.EXPECT().GetTaskByID(gomock.Any(), uint64(1)).Return(existingTask, nil)
			},
			expectErr: "can not edit task",
		},
		{
			name: "repo edit error",
			edit: core.TaskEdit{TaskID: 1, EditorID: 5, Status: &newStatus},
			setup: func(repo *mock_service.MockTasksRepository) {
				repo.EXPECT().GetTaskByID(gomock.Any(), uint64(1)).Return(existingTask, nil)
				repo.EXPECT().EditTask(gomock.Any(), gomock.Any(), gomock.Any()).Return(core.Task{}, errors.New("db error"))
			},
			expectErr: "db error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := mock_service.NewMockTasksRepository(ctrl)
			tt.setup(repo)

			svc := service.NewTasksService(repo)
			task, err := svc.EditTask(context.Background(), tt.edit)
			if tt.expectErr != "" {
				assert.EqualError(t, err, tt.expectErr)
				return
			}
			assert.NoError(t, err)
			if tt.check != nil {
				tt.check(t, task)
			}
		})
	}
}

func TestTasksService_GetTaskHistory(t *testing.T) {
	history := []core.TaskHistory{{ID: 1, TaskID: 10}, {ID: 2, TaskID: 10}}

	tests := []struct {
		name      string
		setup     func(repo *mock_service.MockTasksRepository)
		expectErr bool
	}{
		{
			name: "success",
			setup: func(repo *mock_service.MockTasksRepository) {
				repo.EXPECT().GetTaskHistory(gomock.Any(), uint64(10)).Return(history, nil)
			},
		},
		{
			name: "not found",
			setup: func(repo *mock_service.MockTasksRepository) {
				repo.EXPECT().GetTaskHistory(gomock.Any(), uint64(10)).Return(nil, core.ErrNotFound)
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := mock_service.NewMockTasksRepository(ctrl)
			tt.setup(repo)

			svc := service.NewTasksService(repo)
			result, err := svc.GetTaskHistory(context.Background(), 10)
			if tt.expectErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, history, result)
		})
	}
}