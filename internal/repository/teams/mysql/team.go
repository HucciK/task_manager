package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
		`INSERT INTO teams (owner_id, created_at, name) VALUES (?, ?, ?)`,
		team.OwnerID, team.CreatedAt, team.Name,
	)
	if err != nil {
		return core.Team{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return core.Team{}, err
	}
	team.ID = uint64(id)
	_, err = tx.ExecContext(ctx,
		`INSERT INTO team_members (team_id, user_id, role, joined_at) VALUES (?, ?, ?, ?)`,
		team.ID, team.OwnerID, core.TeamRoleOwner, time.Now(),
	)
	if err != nil {
		return core.Team{}, err
	}

	return team, tx.Commit()
}

func (s *TeamStorage) GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.owner_id, t.name, t.created_at
		FROM teams t
		JOIN team_members tm ON tm.team_id = t.id
		WHERE tm.user_id = ?`,
		userID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: user teams", core.ErrNotFound)
		}
		return nil, err
	}
	defer rows.Close()

	var teams []core.Team
	for rows.Next() {
		var t core.Team
		if err = rows.Scan(&t.ID, &t.OwnerID, &t.Name, &t.CreatedAt); err != nil {
			return nil, err
		}
		teams = append(teams, t)
	}

	return teams, rows.Err()
}

func (s *TeamStorage) GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error) {
	var m core.TeamMember
	err := s.db.QueryRowContext(ctx,
		`SELECT * FROM team_members WHERE team_id = ? AND user_id = ?`,
		teamID, userID,
	).Scan(&m.ID, &m.TeamID, &m.UserID, &m.Role, &m.JoinedAt)
	if err != nil {
		return core.TeamMember{}, fmt.Errorf("%w: team member", core.ErrNotFound)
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
