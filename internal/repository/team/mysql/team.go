package mysql

import (
	"context"
	"database/sql"
	"time"

	"task_manager/internal/core"
)

type TeamStorage struct {
	db *sql.DB
}

func NewTeamStorage(db *sql.DB) *TeamStorage {
	return &TeamStorage{db: db}
}

func (s *TeamStorage) Create(ctx context.Context, team core.Team) (core.Team, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return core.Team{}, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		`INSERT INTO teams (created_by, created_at) VALUES (?, ?)`,
		team.CreatedBy, team.CreatedAt,
	)
	if err != nil {
		return core.Team{}, err
	}

	team.ID, err = result.LastInsertId()
	if err != nil {
		return core.Team{}, err
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO team_members (team_id, user_id, role, joined_at) VALUES (?, ?, ?, ?)`,
		team.ID, team.CreatedBy, core.TeamRoleOwner, time.Now(),
	)
	if err != nil {
		return core.Team{}, err
	}

	return team, tx.Commit()
}

func (s *TeamStorage) GetUserTeams(ctx context.Context, userID int64) ([]core.Team, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.created_by, t.created_at
		FROM teams t
		JOIN team_members tm ON tm.team_id = t.id
		WHERE tm.user_id = ?`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []core.Team
	for rows.Next() {
		var t core.Team
		if err = rows.Scan(&t.ID, &t.CreatedBy, &t.CreatedAt); err != nil {
			return nil, err
		}
		teams = append(teams, t)
	}

	return teams, rows.Err()
}

func (s *TeamStorage) GetMember(ctx context.Context, teamID, userID int64) (core.TeamMember, error) {
	var m core.TeamMember
	err := s.db.QueryRowContext(ctx,
		`SELECT id, team_id, user_id, role, joined_at FROM team_members WHERE team_id = ? AND user_id = ?`,
		teamID, userID,
	).Scan(&m.ID, &m.TeamID, &m.UserID, &m.Role, &m.JoinedAt)
	if err != nil {
		return core.TeamMember{}, err
	}
	return m, nil
}

func (s *TeamStorage) AddMember(ctx context.Context, member core.TeamMember) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO team_members (team_id, user_id, role, joined_at) VALUES (?, ?, ?, ?)`,
		member.TeamID, member.UserID, member.Role, member.JoinedAt,
	)
	return err
}
