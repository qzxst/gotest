package cache

import (
	"context"
	"time"

	"gotest/config"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func InitRedis() error {
	cfg := config.GetConfig()

	RedisClient = redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx := context.Background()
	_, err := RedisClient.Ping(ctx).Result()
	if err != nil {
		return err
	}

	return nil
}

func Set(key string, value interface{}, expiration time.Duration) error {
	return RedisClient.Set(context.Background(), key, value, expiration).Err()
}

func Get(key string) (string, error) {
	return RedisClient.Get(context.Background(), key).Result()
}

func Del(key string) error {
	return RedisClient.Del(context.Background(), key).Err()
}

func Exists(key string) (bool, error) {
	result, err := RedisClient.Exists(context.Background(), key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

func HMSet(ctx context.Context, key string, data interface{}) error {
	return RedisClient.HMSet(ctx, key, data).Err()
}
func HGetAll(ctx context.Context, key string) (map[string]string, error) {
	result, err := RedisClient.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	return result, nil
}
