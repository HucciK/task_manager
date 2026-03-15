package service

import (
	"context"
	"task_manager/internal/core"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Create(ctx context.Context, user core.User) (core.User, error)
	GetByLogin(ctx context.Context, login string) (core.User, error)
	GetByID(ctx context.Context, ID uint64) (core.User, error)
}
type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (u *UserService) GetByID(ctx context.Context, ID uint64) (core.User, error) {
	return u.repo.GetByID(ctx, ID)
}

func (u *UserService) GetByLogin(ctx context.Context, login string) (core.User, error) {
	return u.repo.GetByLogin(ctx, login)
}

func (u *UserService) Create(ctx context.Context, login, password string) (core.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return core.User{}, err
	}
	user := core.User{
		Login:        login,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}
	user, err = u.repo.Create(ctx, user)
	if err != nil {
		return core.User{}, err
	}
	return user, nil
}

func (u *UserService) Login(ctx context.Context, login, password string) (core.User, error) {
	user, err := u.repo.GetByLogin(ctx, login)
	if err != nil {
		return core.User{}, err
	}
	if err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return core.User{}, err
	}
	return user, nil
}
