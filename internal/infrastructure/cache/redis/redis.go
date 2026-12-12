package redis_cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/moond0wner/go-astro-bullshit/internal/domain"
	"github.com/redis/go-redis/v9"
)

type HoroscopeCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewHoroscopeCache(ctx context.Context, cfg Config) (*HoroscopeCache, error) {
	options := &redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	}

	client := redis.NewClient(options)

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return &HoroscopeCache{
		client: client,
		ttl:    cfg.TTL,
	}, nil
}

func (c *HoroscopeCache) Get(ctx context.Context, key string) (domain.Horoscope, bool, error) {
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return domain.Horoscope{}, false, nil
		}
		return domain.Horoscope{}, false, fmt.Errorf("redis get: %w", err)
	}

	var horoscope domain.Horoscope
	if err := json.Unmarshal(data, &horoscope); err != nil {
		return domain.Horoscope{}, false, fmt.Errorf("json unmarshal: %w", err)
	}

	return horoscope, true, nil
}

func (c *HoroscopeCache) Set(ctx context.Context, key string, val domain.Horoscope) error {
	data, err := json.Marshal(val)
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}

	if err := c.client.Set(ctx, key, data, c.ttl).Err(); err != nil {
		return fmt.Errorf("redis set: %w", err)
	}

	return nil
}
