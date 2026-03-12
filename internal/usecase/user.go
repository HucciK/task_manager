package usecase

import (
	"context"
	"task_manager/internal/core"
)

type UserDTO struct {
	User        core.User
	AccessToken string
}

type AuthService interface {
	GenerateToken(ctx context.Context, user core.User) (string, error)
}

type UserService interface {
	Create(ctx context.Context, login, password string) (core.User, error)
	Login(ctx context.Context, login, password string) (core.User, error)
}
type UserUsecase struct {
	auth AuthService
	user UserService
}

func NewUserUsecase(auth AuthService, user UserService) *UserUsecase {
	return &UserUsecase{
		auth: auth,
		user: user,
	}
}

func (uc *UserUsecase) Register(ctx context.Context, login, password string) (UserDTO, error) {
	user, err := uc.user.Create(ctx, login, password)
	if err != nil {
		return UserDTO{}, err
	}
	token, err := uc.auth.GenerateToken(ctx, user)
	if err != nil {
		return UserDTO{}, err
	}
	return UserDTO{
		User:        user,
		AccessToken: token,
	}, nil
}

func (uc *UserUsecase) Login(ctx context.Context, login, password string) (UserDTO, error) {
	user, err := uc.user.Login(ctx, login, password)
	if err != nil {
		return UserDTO{}, err
	}
	token, err := uc.auth.GenerateToken(ctx, user)
	if err != nil {
		return UserDTO{}, err
	}
	return UserDTO{
		User:        user,
		AccessToken: token,
	}, nil
}
