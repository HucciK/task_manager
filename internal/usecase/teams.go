package usecase

import (
	"context"
	"task_manager/internal/core"
)

type TeamsService interface {
	Create(ctx context.Context, ownerID uint64, name string) (core.Team, error)
	GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error)
	Invite(ctx context.Context, invite core.TeamInvite) error
}

type UserProvider interface {
	GetByID(ctx context.Context, ID uint64) (core.User, error)
	GetByLogin(ctx context.Context, login string) (core.User, error)
}
type TeamsUsecase struct {
	teams TeamsService
	users UserProvider
}

func NewTeamsUsecase(teams TeamsService, users UserProvider) *TeamsUsecase {
	return &TeamsUsecase{
		teams: teams,
		users: users,
	}
}

func (u *TeamsUsecase) Create(ctx context.Context, ownerID uint64, name string) (core.Team, error) {
	return u.teams.Create(ctx, ownerID, name)
}

func (u *TeamsUsecase) GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error) {
	return u.teams.GetUserTeams(ctx, userID)
}

func (u *TeamsUsecase) Invite(ctx context.Context, invite core.TeamInvite) error {
	_, err := u.users.GetByID(ctx, invite.InviteeID)
	if err != nil {
		return err
	}
	return u.teams.Invite(ctx, invite)
}
