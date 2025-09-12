package cache

import (
	"context"
	"time"

	"github.com/QMEOWQ/urlShortener/config"
	"github.com/QMEOWQ/urlShortener/internal/model"
	"github.com/redis/go-redis/v9"
)

const urlPrefix = "url:"

// SetURL(ctx context.Context, url repo.Url) error

type RedisCache struct {
	client            *redis.Client
	urlDuration       time.Duration
	emailCodeDuration time.Duration
}

func NewRedisCache(cfg config.RedisConfig) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Address,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	return &RedisCache{
		client:            client,
		urlDuration:       cfg.UrlDuration,
		emailCodeDuration: cfg.EmailCodeDuration,
	}, nil
}

func (c *RedisCache) SetURL(ctx context.Context, url model.URL) error {
	if err := c.client.Set(ctx, urlPrefix+url.ShortCode, url, c.urlDuration).Err(); err != nil {
		return err
	}

	return nil
}

func (c *RedisCache) GetURL(ctx context.Context, shortCode string) (originalURL string, err error) {
	originalURL = c.client.Get(ctx, urlPrefix+shortCode).Val()

	return originalURL, nil

	// data, err := c.client.Get(ctx, shortCode).Bytes()
	// if err == redis.Nil {
	// 	return nil, nil
	// }
	// if err != nil {
	// 	return nil, err
	// }

	// var url repo.Url
	// if err := json.Unmarshal(data, &url); err != nil {
	// 	return nil, err
	// }

	// return &url, nil
}

func (c *RedisCache) DelURL(ctx context.Context, shortCode string) error {
	return c.client.Del(ctx, urlPrefix+shortCode).Err()
}

func (c *RedisCache) Close() error {
	return c.client.Close()
}
