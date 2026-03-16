package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"task_manager/internal/core"
)

const (
	teamByIDKey   = "team:%d"
	teamMemberKey = "team:member:%d:%d"
	userTeamsKey  = "team:user:%d"
	teamCacheTTL  = time.Minute * 5
)

type TeamCache struct {
	rdb *redis.Client
}

func NewTeamCache(rdb *redis.Client) *TeamCache {
	return &TeamCache{rdb: rdb}
}

func (c *TeamCache) GetMember(ctx context.Context, teamID, userID uint64) (core.TeamMember, error) {
	data, err := c.rdb.Get(ctx, fmt.Sprintf(teamMemberKey, teamID, userID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return core.TeamMember{}, fmt.Errorf("%w: team member", core.ErrNotFound)
		}
		return core.TeamMember{}, err
	}
	var member core.TeamMember
	return member, json.Unmarshal(data, &member)
}

func (c *TeamCache) SetMember(ctx context.Context, member core.TeamMember) error {
	data, err := json.Marshal(member)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, fmt.Sprintf(teamMemberKey, member.TeamID, member.UserID), data, teamCacheTTL).Err()
}

func (c *TeamCache) GetUserTeams(ctx context.Context, userID uint64) ([]core.Team, error) {
	data, err := c.rdb.Get(ctx, fmt.Sprintf(userTeamsKey, userID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, fmt.Errorf("%w: user teams", core.ErrNotFound)
		}
		return nil, err
	}
	var teams []core.Team
	return teams, json.Unmarshal(data, &teams)
}

func (c *TeamCache) SetUserTeams(ctx context.Context, userID uint64, teams []core.Team) error {
	data, err := json.Marshal(teams)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, fmt.Sprintf(userTeamsKey, userID), data, teamCacheTTL).Err()
}

func (c *TeamCache) DeleteUserTeams(ctx context.Context, userID uint64) error {
	return c.rdb.Del(ctx, fmt.Sprintf(userTeamsKey, userID)).Err()
}

func (c *TeamCache) GetTeam(ctx context.Context, id uint64) (core.Team, error) {
	data, err := c.rdb.Get(ctx, fmt.Sprintf(teamByIDKey, id)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return core.Team{}, fmt.Errorf("%w: team by id", core.ErrNotFound)
		}
		return core.Team{}, err
	}
	var team core.Team
	return team, json.Unmarshal(data, &team)
}

func (c *TeamCache) SetTeam(ctx context.Context, team core.Team) error {
	data, err := json.Marshal(team)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, fmt.Sprintf(teamByIDKey, team.ID), data, teamCacheTTL).Err()
}
