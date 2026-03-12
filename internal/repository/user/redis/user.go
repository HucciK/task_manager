package redis

import (
	"context"
	"encoding/json"
	"errors"
	"task_manager/internal/core"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	userByLoginKey = "user:login:"
)

const (
	ttl = time.Minute * 5
)

type UserCache struct {
	rdb *redis.Client
}

func NewUserCache(rdb *redis.Client) *UserCache {
	return &UserCache{rdb: rdb}
}

func (r *UserCache) SetByLogin(ctx context.Context, user core.User) error {
	key := userByLoginKey + user.Login
	data, err := json.Marshal(user)
	if err != nil {
		return err
	}
	r.rdb.Set(ctx, key, data, ttl)
	return nil
}

func (u *UserCache) GetByLogin(ctx context.Context, login string) (core.User, error) {
	key := userByLoginKey + login
	data, err := u.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return core.User{}, core.ErrUserNotFound
		}
		return core.User{}, err
	}
	var user core.User
	if err = json.Unmarshal(data, &user); err != nil {
		return user, err
	}
	return user, nil
}
