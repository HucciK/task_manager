package teams

import (
	"context"
	"errors"

	"task_manager/internal/core"
)

type Cache interface {
	GetTeam(ctx context.Context, id uint64) (core.Team, error)
	SetTeam(ctx context.Context, team core.Team) error
	GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error)
	SetMember(ctx context.Context, member core.TeamMember) error
	GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error)
	SetUserTeams(ctx context.Context, userID uint64, teams []core.Team) error
	DeleteUserTeams(ctx context.Context, userID uint64) error
}

type Storage interface {
	Create(ctx context.Context, team core.Team) (core.Team, error)
	GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error)
	GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error)
	AddMember(ctx context.Context, member core.TeamMember) error
}

type Repository struct {
	cache   Cache
	storage Storage
}

func NewRepository(cache Cache, storage Storage) *Repository {
	return &Repository{cache: cache, storage: storage}
}

func (r *Repository) Create(ctx context.Context, team core.Team) (core.Team, error) {
	created, err := r.storage.Create(ctx, team)
	if err != nil {
		return core.Team{}, err
	}
	if err = r.cache.SetTeam(ctx, created); err != nil {
		// todo warn
	}
	if err = r.cache.DeleteUserTeams(ctx, created.OwnerID); err != nil {
		// todo warn
	}
	return created, nil
}

func (r *Repository) GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error) {
	teams, err := r.cache.GetUserTeams(ctx, userID)
	if err == nil {
		return teams, nil
	}
	if !errors.Is(err, core.ErrNotFound) {
		return nil, err
	}
	teams, err = r.storage.GetUserTeams(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err = r.cache.SetUserTeams(ctx, userID, teams); err != nil {
		// todo warn
	}
	return teams, nil
}

func (r *Repository) GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error) {
	member, err := r.cache.GetMember(ctx, teamID, userID)
	if err == nil {
		return member, nil
	}
	if !errors.Is(err, core.ErrNotFound) {
		return core.TeamMember{}, err
	}
	member, err = r.storage.GetMember(ctx, teamID, userID)
	if err != nil {
		return core.TeamMember{}, err
	}
	if err = r.cache.SetMember(ctx, member); err != nil {
		// todo warn
	}
	return member, nil
}

func (r *Repository) AddMember(ctx context.Context, member core.TeamMember) error {
	if err := r.storage.AddMember(ctx, member); err != nil {
		return err
	}
	if err := r.cache.DeleteUserTeams(ctx, member.UserID); err != nil {
		// todo warn
	}
	return nil
}