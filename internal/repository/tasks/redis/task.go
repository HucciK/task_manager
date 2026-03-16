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
	taskByIDKey = "task:%d"
	taskTTL     = time.Minute * 5
)

type TaskCache struct {
	rdb *redis.Client
}

func NewTaskCache(rdb *redis.Client) *TaskCache {
	return &TaskCache{rdb: rdb}
}

func (c *TaskCache) GetByID(ctx context.Context, id uint64) (core.Task, error) {
	data, err := c.rdb.Get(ctx, fmt.Sprintf(taskByIDKey, id)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return core.Task{}, fmt.Errorf("%w: task by id", core.ErrNotFound)
		}
		return core.Task{}, err
	}
	var task core.Task
	return task, json.Unmarshal(data, &task)
}

func (c *TaskCache) Set(ctx context.Context, task core.Task) error {
	data, err := json.Marshal(task)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, fmt.Sprintf(taskByIDKey, task.ID), data, taskTTL).Err()
}

func (c *TaskCache) Delete(ctx context.Context, id uint64) error {
	return c.rdb.Del(ctx, fmt.Sprintf(taskByIDKey, id)).Err()
}