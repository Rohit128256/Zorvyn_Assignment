package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisDB struct {
	Client *redis.Client
}

func NewRedisDB(goRedisClient *redis.Client) *RedisDB {
	return &RedisDB{
		Client: goRedisClient,
	}
}

// set a value in redis with expiry time
func (r *RedisDB) Set(ctx context.Context, key string, value any, exp_time int) error {

	expiration := time.Duration(exp_time) * time.Second

	err := r.Client.Set(ctx, key, value, expiration).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *RedisDB) Get(ctx context.Context, key string) (string, error) {
	return r.Client.Get(ctx, key).Result()
}

// remove anything using it's key from redis
func (r *RedisDB) Remove(ctx context.Context, key ...string) error {
	return r.Client.Del(ctx, key...).Err()
}

// set expiry time for anything using it's key
func (r *RedisDB) Expire(ctx context.Context, key string, exp_time int) error {
	expiration := time.Duration(exp_time) * time.Minute
	err := r.Client.Expire(ctx, key, expiration).Err()
	if err != nil {
		return err
	}
	return nil
}

// Returns a Redis Pipeliner to batch commands and reduce network trips
func (r *RedisDB) Pipeline() redis.Pipeliner {
	return r.Client.Pipeline()
}
