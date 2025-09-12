package cache

import (
	"context"

	"github.com/redis/go-redis/v9"
)

const viewPrefix = "view:"

func (r *RedisCache) IncreViews(ctx context.Context, shortCode string) error {
	return r.client.Incr(ctx, viewPrefix+shortCode).Err()
}

func (r *RedisCache) ScanViews(ctx context.Context, cursor uint64, batchSize int64) (keys []string, nextCursor uint64, err error) {
	return r.client.Scan(ctx, cursor, viewPrefix, batchSize).Result()
}

func (r *RedisCache) GetViews(ctx context.Context, shortCode string) (int, error) {
	views, err := r.client.Get(ctx, viewPrefix+shortCode).Int()
	if err == redis.Nil {
		return 0, nil
	}

	if err != nil {
		return 0, err
	}

	return views, nil
}

func (r *RedisCache) DelViews(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}
