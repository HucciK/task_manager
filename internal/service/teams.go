package service

import (
	"context"
	"errors"
	"time"

	"task_manager/internal/core"
)

var ErrForbidden = errors.New("forbidden")

type TeamRepository interface {
	Create(ctx context.Context, team core.Team) (core.Team, error)
	GetUserTeams(ctx context.Context, userID int64) ([]core.Team, error)
	GetMember(ctx context.Context, teamID, userID int64) (core.TeamMember, error)
	AddMember(ctx context.Context, member core.TeamMember) error
}

type TeamsService struct {
	repo TeamRepository
}

func NewTeamsService(repo TeamRepository) *TeamsService {
	return &TeamsService{repo: repo}
}

func (s *TeamsService) Create(ctx context.Context, ownerID int64, name string) (core.Team, error) {
	team := core.Team{
		Name:      name,
		CreatedBy: ownerID,
		CreatedAt: time.Now(),
	}
	return s.repo.Create(ctx, team)
}

func (s *TeamsService) GetUserTeams(ctx context.Context, userID int64) ([]core.Team, error) {
	return s.repo.GetUserTeams(ctx, userID)
}

func (s *TeamsService) Invite(ctx context.Context, teamID, inviterID, userID int64, role core.TeamRole) error {
	inviter, err := s.repo.GetMember(ctx, teamID, inviterID)
	if err != nil {
		return err
	}
	if !inviter.Role.CanInvite() {
		return ErrForbidden
	}

	return s.repo.AddMember(ctx, core.TeamMember{
		TeamID:   teamID,
		UserID:   userID,
		Role:     role,
		JoinedAt: time.Now(),
	})
}
