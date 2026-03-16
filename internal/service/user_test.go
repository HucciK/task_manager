package service_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"

	"task_manager/internal/core"
	"task_manager/internal/service"
	mock_service "task_manager/internal/service/mocks"
)

func TestUserService_Login(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	validUser := core.User{ID: 1, Login: "ivan", PasswordHash: string(hash)}

	tests := []struct {
		name      string
		setup     func(repo *mock_service.MockUserRepository)
		password  string
		expectErr error
	}{
		{
			name: "success",
			setup: func(repo *mock_service.MockUserRepository) {
				repo.EXPECT().GetByLogin(gomock.Any(), "ivan").Return(validUser, nil)
			},
			password: "secret",
		},
		{
			name: "user not found",
			setup: func(repo *mock_service.MockUserRepository) {
				repo.EXPECT().GetByLogin(gomock.Any(), "ivan").Return(core.User{}, core.ErrNotFound)
			},
			password:  "secret",
			expectErr: core.ErrNotFound,
		},
		{
			name: "wrong password",
			setup: func(repo *mock_service.MockUserRepository) {
				repo.EXPECT().GetByLogin(gomock.Any(), "ivan").Return(validUser, nil)
			},
			password:  "wrongpassword",
			expectErr: bcrypt.ErrMismatchedHashAndPassword,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := mock_service.NewMockUserRepository(ctrl)
			tt.setup(repo)

			svc := service.NewUserService(repo)
			user, err := svc.Login(context.Background(), "ivan", tt.password)
			if err != nil {
				assert.Equal(t, tt.expectErr, err)
				return
			}
			assert.Equal(t, validUser, user)
		})
	}
}

func TestUserService_Create(t *testing.T) {
	login := "ivan"
	password := "secret"
	tests := []struct {
		name      string
		password  string
		setup     func(repo *mock_service.MockUserRepository)
		expectErr error
	}{
		{
			name:     "success",
			password: password,
			setup: func(repo *mock_service.MockUserRepository) {
				repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, u core.User) (core.User, error) {
						u.ID = 1
						return u, nil
					},
				)
			},
		},
		{
			name:     "repo error",
			password: password,
			setup: func(repo *mock_service.MockUserRepository) {
				repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(core.User{}, core.ErrNotFound)
			},
			expectErr: core.ErrNotFound,
		},
		{
			name:      "too long password",
			password:  strings.Repeat(password, 100),
			setup:     func(repo *mock_service.MockUserRepository) {},
			expectErr: bcrypt.ErrPasswordTooLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := mock_service.NewMockUserRepository(ctrl)
			tt.setup(repo)

			svc := service.NewUserService(repo)
			user, err := svc.Create(context.Background(), login, tt.password)
			if err != nil {
				assert.Equal(t, tt.expectErr, err)
				return
			}
			assert.Equal(t, uint64(1), user.ID)
			assert.Equal(t, login, user.Login)
			assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)))
		})
	}
}
