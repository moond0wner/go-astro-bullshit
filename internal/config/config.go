package config

import (
	"fmt"
	"os"

	redis_cache "github.com/moond0wner/go-astro-bullshit/internal/infrastructure/cache/redis"
	"github.com/moond0wner/go-astro-bullshit/internal/infrastructure/yandexai"
	transport_http "github.com/moond0wner/go-astro-bullshit/internal/transport/http"
)

type Config struct {
	ENV string `env:"ENV"`

	HTTP   transport_http.Config
	Yandex yandexai.Config
	Redis  redis_cache.Config
}

func NewConfig() (*Config, error) {
	environment := os.Getenv("ENV")
	if environment == "" {
		return nil, fmt.Errorf("empty env")
	}

	httpCfg, err := transport_http.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("http config: %w", err)
	}

	yandexCfg, err := yandexai.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("yandex config: %w", err)
	}

	redisCfg, err := redis_cache.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("redis config: %w", err)
	}

	return &Config{
		ENV:    environment,
		HTTP:   httpCfg,
		Yandex: yandexCfg,
		Redis:  redisCfg,
	}, nil
}

func NewConfigMust() *Config {
	cfg, err := NewConfig()
	if err != nil {
		panic(err)
	}

	return cfg
}
