package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/agent-sandbox/api/pkg/models"
	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client *redis.Client
	queue  string
}

func NewRedisQueue(redisURL string) (*RedisQueue, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	
	client := redis.NewClient(opt)
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	
	return &RedisQueue{
		client: client,
		queue:  "execution:queue",
	}, nil
}

func (q *RedisQueue) Enqueue(ctx context.Context, execution *models.Execution) error {
	data, err := json.Marshal(execution)
	if err != nil {
		return err
	}
	
	return q.client.LPush(ctx, q.queue, data).Err()
}

func (q *RedisQueue) StoreExecution(ctx context.Context, execution *models.Execution) error {
	data, err := json.Marshal(execution)
	if err != nil {
		return err
	}
	
	key := "execution:" + execution.ID
	return q.client.Set(ctx, key, data, 1*time.Hour).Err()
}

func (q *RedisQueue) GetExecution(ctx context.Context, id string) (*models.Execution, error) {
	key := "execution:" + id
	data, err := q.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	
	var execution models.Execution
	if err := json.Unmarshal([]byte(data), &execution); err != nil {
		return nil, err
	}
	
	return &execution, nil
}

func (q *RedisQueue) Close() error {
	return q.client.Close()
}