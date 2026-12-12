package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/moond0wner/go-astro-bullshit/internal/config"
	redis_cache "github.com/moond0wner/go-astro-bullshit/internal/infrastructure/cache/redis"
	"github.com/moond0wner/go-astro-bullshit/internal/infrastructure/yandexai"
	core_logger "github.com/moond0wner/go-astro-bullshit/internal/logger"
	transport_http "github.com/moond0wner/go-astro-bullshit/internal/transport/http"
	"github.com/moond0wner/go-astro-bullshit/internal/usecase"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGTERM,
		syscall.SIGINT,
	)
	defer cancel()

	coreConfig := config.NewConfigMust()

	log := core_logger.SetupLogger(coreConfig.ENV)

	log.Info("config loaded", "env", coreConfig.ENV)
	log.Info("CORS", slog.Any("origins", coreConfig.HTTP.AllowedOrigins))
	cache, err := redis_cache.NewHoroscopeCache(ctx, coreConfig.Redis)
	if err != nil {
		log.Error("error create redis cache", core_logger.Err(err))
	}

	aiClient := yandexai.NewClient(coreConfig.Yandex, log)
	service := usecase.NewHoroscopeUseCase(aiClient, cache, log, coreConfig.Yandex.MaxConcurencyRequests)
	httpHandler := transport_http.NewHandler(service)
	httpServer := transport_http.NewServer(
		coreConfig.HTTP,
		log,
		transport_http.CORS(coreConfig.HTTP.AllowedOrigins),
		transport_http.RequestID(),
		transport_http.Logger(log),
		transport_http.Trace(),
		transport_http.Panic(),
	)

	httpServer.RegisterRoutes(httpHandler.Routes()...)

	httpServer.MustRun(ctx)
	log.Info("Application is stopped")
}
