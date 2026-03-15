package teams

import (
	"context"

	"task_manager/internal/core"
)

type Storage interface {
	Create(ctx context.Context, team core.Team) (core.Team, error)
	GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error)
	GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error)
	AddMember(ctx context.Context, member core.TeamMember) error
}

type Repository struct {
	storage Storage
}

func NewRepository(storage Storage) *Repository {
	return &Repository{storage: storage}
}

func (r *Repository) Create(ctx context.Context, team core.Team) (core.Team, error) {
	return r.storage.Create(ctx, team)
}

func (r *Repository) GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error) {
	return r.storage.GetUserTeams(ctx, userID)
}

func (r *Repository) GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error) {
	return r.storage.GetMember(ctx, teamID, userID)
}

func (r *Repository) AddMember(ctx context.Context, member core.TeamMember) error {
	return r.storage.AddMember(ctx, member)
}
