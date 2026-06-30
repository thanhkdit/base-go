package third_services

import (
	"context"
	"fmt"
	"go-base-api/global"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type CacheService struct {
	client *redis.Client
}

func NewCacheService() *CacheService {
	r := global.Config.Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%v", r.Host, r.Port),
		Password: r.Password, // no password set
		DB:       r.Database, // use default DB
		PoolSize: r.PoolSize,
	})
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Println("redis Ping fail:", err)
		return nil
	}
	fmt.Println("redis init success")

	return &CacheService{
		client: rdb,
	}
}

func (r *CacheService) Set(key string, value interface{}, expiration time.Duration) error {
	ctx := context.Background()

	return r.client.Set(ctx, key, value, expiration).Err()
}

func (r *CacheService) Get(key string) (string, error) {
	ctx := context.Background()
	return r.client.Get(ctx, key).Result()
}

func (r *CacheService) Delete(key string) error {
	ctx := context.Background()
	return r.client.Del(ctx, key).Err()
}

// Atomic increment (should be used for counters)
func (r *CacheService) Incr(key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}

// Set TTL for a key (usually used for atomic counters: Incr)
func (r *CacheService) Expire(key string, expiration time.Duration) error {
	return r.client.Expire(ctx, key, expiration).Err()
}
