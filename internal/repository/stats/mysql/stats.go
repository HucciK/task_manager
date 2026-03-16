package mysql

import (
	"context"
	"database/sql"
	"task_manager/internal/core"
)

type StatsStorage struct {
	db *sql.DB
}

func NewStatsStorage(db *sql.DB) *StatsStorage {
	return &StatsStorage{db: db}
}

func (s *StatsStorage) TeamsOverview(ctx context.Context, days int) ([]core.TeamOverview, error) {
	query := `
		SELECT t.name, COUNT(DISTINCT tm.user_id), COUNT(ts.id)
		FROM teams t
		LEFT JOIN team_members tm
		ON tm.team_id = t.id
		LEFT JOIN tasks ts
		ON ts.assignee_id = tm.user_id
		AND ts.team_id = tm.team_id
		AND ts.status = 3
		AND ts.updated_at >= INTERVAL ? day
		GROUP BY t.id
	`
	rows, err := s.db.QueryContext(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var overviews []core.TeamOverview
	for rows.Next() {
		var t core.TeamOverview
		if err = rows.Scan(&t.Name, &t.Members, &t.TasksDone); err != nil {
			return nil, err
		}
		overviews = append(overviews, t)
	}
	return overviews, nil
}

func (s *StatsStorage) InvalidTasksAssignee(ctx context.Context, teamId int) ([]core.Task, error) {
	query := `
		SELECT *
		FROM tasks ts
		JOIN team_members tm
		ON ts.assignee_id = tm.user_id
		LEFT JOIN teams t
		ON tm.team_id = t.id
		WHERE t.id IS NULL
	`

	rows, err := s.db.QueryContext(ctx, query, teamId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []core.Task
	for rows.Next() {
		var t core.Task
		if err = rows.Scan(&t.ID, &t.Status, &t.TeamID, &t.AssigneeID, &t.CreatorID, &t.Description, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, err
}
