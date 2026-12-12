package usecase

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// 1. Сколько запросов было объединено через Singleflight
	// (т.е. пользователи ждали ответа друг друга)
	SingleflightSharedTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "astro_singleflight_shared_total",
		Help: "Total number of requests that shared a singleflight result",
	})

	// 2. Сколько запросов стояло в очереди к Yandex (семафор)
	// (показывает, насколько сильно ты упираешься в лимит)
	SemaphoreWaitTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "astro_semaphore_wait_total",
		Help: "Total number of requests that had to wait for AI semaphore",
	})

	// 3. Сколько раз нейросеть вернула битый JSON (фолбэк)
	AIInvalidJSONTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "astro_ai_invalid_json_total",
		Help: "Total number of times AI returned invalid JSON",
	})

	// 4. Время выполнения запроса к AI (гистограмма)
	// Покажет, насколько быстро (или медленно) отвечает Yandex
	AIRequestDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "astro_ai_request_duration_seconds",
		Help:    "Duration of AI generation requests",
		Buckets: prometheus.DefBuckets,
	})
)
