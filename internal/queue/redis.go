package queue

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client *redis.Client
}

func NewRedisQueue(url string) *RedisQueue {
	client := redis.NewClient(&redis.Options{Addr: url})
	return &RedisQueue{client: client}
}

func (s *RedisQueue) Push(ctx context.Context, eventID int) error {
	return s.client.LPush(ctx, "webhook_queue", eventID).Err()
}

func (s *RedisQueue) Pop(ctx context.Context) (string, error) {
     result, err := s.client.BRPop(ctx, 0, "webhook_queue").Result()
     if err != nil {
         return "", err
     }
     return result[1], nil
 }