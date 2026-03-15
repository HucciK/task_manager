package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"task_manager/internal/core"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	userByIDKey    = "user:%d"
	userByLoginKey = "user:login:%s"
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

func (r *UserCache) Set(ctx context.Context, user core.User) error {
	data, err := json.Marshal(user)
	if err != nil {
		return err
	}
	idKey := fmt.Sprintf(userByIDKey, user.ID)
	loginKey := fmt.Sprintf(userByLoginKey, user.Login)

	pipe := r.rdb.Pipeline()
	pipe.Set(ctx, idKey, data, ttl)
	pipe.Set(ctx, loginKey, strconv.Itoa(int(user.ID)), ttl)
	_, err = pipe.Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}

// GetByLogin — сначала тянем ID, потом данные
func (r *UserCache) GetByLogin(ctx context.Context, login string) (core.User, error) {
	loginKey := fmt.Sprintf(userByLoginKey, login)
	idStr, err := r.rdb.Get(ctx, loginKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return core.User{}, fmt.Errorf("%w: user by login", core.ErrNotFound)
		}
		return core.User{}, err
	}
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return core.User{}, err
	}
	return r.GetByID(ctx, id)
}

// GetByID — прямой доступ по данным
func (r *UserCache) GetByID(ctx context.Context, id uint64) (core.User, error) {
	data, err := r.rdb.Get(ctx, fmt.Sprintf(userByIDKey, id)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return core.User{}, fmt.Errorf("%w: user by login", core.ErrNotFound)
		}
		return core.User{}, err
	}
	var user core.User
	return user, json.Unmarshal(data, &user)
}
