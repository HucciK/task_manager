package service

import (
	"context"
	"time"

	"task_manager/internal/core"
)

type TeamRepository interface {
	Create(ctx context.Context, team core.Team) (core.Team, error)
	GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error)
	GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error)
	AddMember(ctx context.Context, member core.TeamMember) error
}

type TeamsService struct {
	repo TeamRepository
}

func NewTeamsService(repo TeamRepository) *TeamsService {
	return &TeamsService{repo: repo}
}

func (s *TeamsService) Create(ctx context.Context, ownerID uint64, name string) (core.Team, error) {
	team := core.Team{
		Name:      name,
		OwnerID:   ownerID,
		CreatedAt: time.Now(),
	}
	return s.repo.Create(ctx, team)
}

func (s *TeamsService) GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error) {
	return s.repo.GetUserTeams(ctx, userID)
}

func (s *TeamsService) GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error) {
	return s.repo.GetMember(ctx, teamID, userID)
}

func (s *TeamsService) Invite(ctx context.Context, invite core.TeamInvite) error {
	inviter, err := s.repo.GetMember(ctx, invite.TeamID, invite.InviterID)
	if err != nil {
		return core.ErrCantInviteToTeam
	}
	if !inviter.CanInvite() {
		return core.ErrCantInviteToTeam
	}

	return s.repo.AddMember(ctx, core.TeamMember{
		TeamID:   invite.TeamID,
		UserID:   invite.InviteeID,
		Role:     invite.Role,
		JoinedAt: time.Now(),
	})
}
