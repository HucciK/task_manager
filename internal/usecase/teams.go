package usecase

import (
	"context"
	"task_manager/internal/core"
)

type TeamsService interface {
	Create(ctx context.Context, ownerID int64, name string) (core.Team, error)
	GetUserTeams(ctx context.Context, userID int64) ([]core.Team, error)
	Invite(ctx context.Context, teamID, inviterID, userID int64, role core.TeamRole) error
}
type TeamsUsecase struct {
	service TeamsService
}

func NewTeamsUsecase(service TeamsService) *TeamsUsecase {
	return &TeamsUsecase{service: service}
}

func (u *TeamsUsecase) Create(ctx context.Context, ownerID int64, name string) (core.Team, error) {
	return u.service.Create(ctx, ownerID, name)
}

func (u *TeamsUsecase) GetUserTeams(ctx context.Context, userID int64) ([]core.Team, error) {
	return u.service.GetUserTeams(ctx, userID)
}

func (u *TeamsUsecase) Invite(ctx context.Context, teamID, inviterID, userID int64, role core.TeamRole) error {
	return u.service.Invite(ctx, teamID, inviterID, userID, role)
}
