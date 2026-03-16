package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"task_manager/internal/core"
	"task_manager/internal/service"
	mock_service "task_manager/internal/service/mocks"
)

func TestTeamsService_Create(t *testing.T) {
	tests := []struct {
		name      string
		ownerID   uint64
		teamName  string
		setup     func(repo *mock_service.MockTeamRepository)
		expectErr bool
	}{
		{
			name:     "success",
			ownerID:  1,
			teamName: "backend",
			setup: func(repo *mock_service.MockTeamRepository) {
				repo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, t core.Team) (core.Team, error) {
						t.ID = 10
						return t, nil
					},
				)
			},
		},
		{
			name:     "repo error",
			ownerID:  1,
			teamName: "backend",
			setup: func(repo *mock_service.MockTeamRepository) {
				repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(core.Team{}, errors.New("db error"))
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := mock_service.NewMockTeamRepository(ctrl)
			tt.setup(repo)

			svc := service.NewTeamsService(repo)
			team, err := svc.Create(context.Background(), tt.ownerID, tt.teamName)
			if tt.expectErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.teamName, team.Name)
			assert.Equal(t, tt.ownerID, team.OwnerID)
			assert.Equal(t, uint64(10), team.ID)
		})
	}
}

func TestTeamsService_Invite(t *testing.T) {
	inviter := core.TeamMember{ID: 1, TeamID: 5, UserID: 10, Role: core.TeamRoleAdmin}
	memberInvite := core.TeamInvite{TeamID: 5, InviterID: 10, InviteeID: 20, Role: core.TeamRoleMember}

	tests := []struct {
		name      string
		invite    core.TeamInvite
		setup     func(repo *mock_service.MockTeamRepository)
		expectErr error
	}{
		{
			name:   "success",
			invite: memberInvite,
			setup: func(repo *mock_service.MockTeamRepository) {
				repo.EXPECT().GetMember(gomock.Any(), uint64(5), uint64(10)).Return(inviter, nil)
				repo.EXPECT().AddMember(gomock.Any(), gomock.Any()).Return(nil)
			},
		},
		{
			name:   "inviter not found",
			invite: memberInvite,
			setup: func(repo *mock_service.MockTeamRepository) {
				repo.EXPECT().GetMember(gomock.Any(), uint64(5), uint64(10)).Return(core.TeamMember{}, core.ErrNotFound)
			},
			expectErr: core.ErrCantInviteToTeam,
		},
		{
			name:   "inviter has no rights",
			invite: memberInvite,
			setup: func(repo *mock_service.MockTeamRepository) {
				repo.EXPECT().GetMember(gomock.Any(), uint64(5), uint64(10)).Return(
					core.TeamMember{Role: core.TeamRoleMember}, nil,
				)
			},
			expectErr: core.ErrCantInviteToTeam,
		},
		{
			name:   "add member repo error",
			invite: memberInvite,
			setup: func(repo *mock_service.MockTeamRepository) {
				repo.EXPECT().GetMember(gomock.Any(), uint64(5), uint64(10)).Return(inviter, nil)
				repo.EXPECT().AddMember(gomock.Any(), gomock.Any()).Return(errors.New("db error"))
			},
			expectErr: errors.New("db error"), // sentinel — проверяем через EqualError
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := mock_service.NewMockTeamRepository(ctrl)
			tt.setup(repo)

			svc := service.NewTeamsService(repo)
			err := svc.Invite(context.Background(), tt.invite)
			if tt.expectErr != nil {
				assert.EqualError(t, err, tt.expectErr.Error())
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestTeamsService_GetUserTeams(t *testing.T) {
	teams := []core.Team{{ID: 1, Name: "backend"}, {ID: 2, Name: "frontend"}}

	tests := []struct {
		name      string
		setup     func(repo *mock_service.MockTeamRepository)
		expectErr bool
	}{
		{
			name: "success",
			setup: func(repo *mock_service.MockTeamRepository) {
				repo.EXPECT().GetUserTeams(gomock.Any(), uint64(1)).Return(teams, nil)
			},
		},
		{
			name: "repo error",
			setup: func(repo *mock_service.MockTeamRepository) {
				repo.EXPECT().GetUserTeams(gomock.Any(), uint64(1)).Return(nil, core.ErrNotFound)
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := mock_service.NewMockTeamRepository(ctrl)
			tt.setup(repo)

			svc := service.NewTeamsService(repo)
			result, err := svc.GetUserTeams(context.Background(), 1)
			if tt.expectErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, teams, result)
		})
	}
}