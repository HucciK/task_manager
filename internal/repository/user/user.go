package user

import (
	"context"
	"errors"
	"task_manager/internal/core"
)

type Cache interface {
	SetByLogin(ctx context.Context, user core.User) error
	GetByLogin(ctx context.Context, login string) (core.User, error)
}

type Storage interface {
	Create(ctx context.Context, user core.User) (core.User, error)
	GetByLogin(ctx context.Context, login string) (core.User, error)
}
type Repository struct {
	cache   Cache
	storage Storage
}

func NewRepository(cache Cache, storage Storage) *Repository {
	return &Repository{cache: cache, storage: storage}
}

func (r *Repository) Create(ctx context.Context, user core.User) (core.User, error) {
	return r.storage.Create(ctx, user)
}

func (r *Repository) GetByLogin(ctx context.Context, login string) (core.User, error) {
	user, err := r.cache.GetByLogin(ctx, login)
	if err != nil && !errors.Is(err, core.ErrUserNotFound) {
		return core.User{}, err
	}
	user, err = r.storage.GetByLogin(ctx, login)
	if err != nil {
		return core.User{}, err
	}
	if err = r.cache.SetByLogin(ctx, user); err != nil {

	}
	return user, nil
}
