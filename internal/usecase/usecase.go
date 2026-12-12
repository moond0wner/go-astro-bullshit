package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/moond0wner/go-astro-bullshit/internal/domain"
	"github.com/moond0wner/go-astro-bullshit/internal/infrastructure/yandexai"
	core_logger "github.com/moond0wner/go-astro-bullshit/internal/logger"
	"golang.org/x/sync/semaphore"
	"golang.org/x/sync/singleflight"
)

type AIClient interface {
	AIOutput(ctx context.Context, input string) (domain.Horoscope, error)
}

type HoroscopeCache interface {
	Get(ctx context.Context, key string) (domain.Horoscope, bool, error)
	Set(ctx context.Context, key string, val domain.Horoscope) error
}

type HoroscopeUseCase struct {
	ai    AIClient
	cache HoroscopeCache
	log   *slog.Logger
	sf    singleflight.Group
	sem   *semaphore.Weighted
}

func NewHoroscopeUseCase(ai AIClient, cache HoroscopeCache, log *slog.Logger, maxConcurencyRequests int) *HoroscopeUseCase {
	return &HoroscopeUseCase{
		ai:    ai,
		cache: cache,
		log:   log,
		sem:   semaphore.NewWeighted(int64(maxConcurencyRequests)),
	}
}

func (uc *HoroscopeUseCase) GetDailyHoroscope(ctx context.Context, dateBorn string, rawSignOrDate string, role string) (domain.Horoscope, error) {
	const op = "HoroscopeUseCase.GetDailyHoroscope"
	var sign string
	var err error

	if dateBorn != "" {
		sign, err = parseZodiac(dateBorn)
		if err != nil {
			return domain.Horoscope{}, fmt.Errorf("%s: %w", op, err)
		}
	} else {
		sign, err = parseZodiac(rawSignOrDate)
		if err != nil {
			return domain.Horoscope{}, fmt.Errorf("%s: %w", op, err)
		}
	}

	isMismatch := false
	if dateBorn != "" && rawSignOrDate != "" {
		userSign, err := parseZodiac(rawSignOrDate)
		if err == nil && userSign != sign {
			isMismatch = true
		}
	}

	role = strings.TrimSpace(role)

	today := time.Now().Format("2006-01-02")
	cacheKey := fmt.Sprintf("%s:%s:%s:%s:%t", today, sign, rawSignOrDate, strings.ToLower(role), isMismatch)

	uc.log.Debug("текущий cachekey", slog.String("cachekey", cacheKey))

	cached, ok, err := uc.cache.Get(ctx, cacheKey)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return domain.Horoscope{}, fmt.Errorf("%s: %w", op, err)
		}
		uc.log.Warn("failed to get info from cache", core_logger.Err(err))
	} else if ok {
		uc.log.Debug("этот cachekey уже находится в редисе, отдаём оттуда", slog.String("cachekey", cacheKey))
		return cached, nil
	}
	uc.log.Debug("cachekey нет в редисе, формируем промпт")

	promptInput := fmt.Sprintf("Знак: %s", sign)
	if dateBorn != "" {
		promptInput += fmt.Sprintf(", дата рождения: %s", dateBorn)
	}
	if isMismatch {
		uc.log.Debug("Обнаружено несоответствие даты рождения и знаку зодиака, формируем плохой гороскоп!")
		promptInput += fmt.Sprintf(". ВНИМАНИЕ: Пользователь ввел знак '%s', но его дата рождения соответствует знаку '%s'. Сгенерируй ОЧЕНЬ ужасный гороскоп для человека в рамках заданной тебе JSON структуры, используя валидацию которую я тебе дал.", rawSignOrDate, sign)
		uc.log.Debug(promptInput)
	}
	if role != "" {
		promptInput += fmt.Sprintf(", роль в IT: %s", role)
	}

	safeCtx := context.WithoutCancel(ctx)
	result, err, shared := uc.sf.Do(cacheKey, func() (interface{}, error) {
		if uc.sem.TryAcquire(1) {

		} else {
			SemaphoreWaitTotal.Inc()
			if err := uc.sem.Acquire(safeCtx, 1); err != nil {
				return nil, fmt.Errorf("%s: failed to acquire ai semaphore: %w", op, err)
			}
		}
		defer uc.sem.Release(1)

		start := time.Now()
		defer func() {
			AIRequestDuration.Observe(time.Since(start).Seconds())
		}()
		return uc.ai.AIOutput(safeCtx, promptInput)
	})

	if shared {
		SingleflightSharedTotal.Inc()
	}

	if err != nil {
		if errors.Is(err, yandexai.ErrInvalidJSON) {
			AIInvalidJSONTotal.Inc()
			uc.log.Debug("AI вернула неверный JSON, отправляем заглушку без кеширования")
			return result.(domain.Horoscope), nil
		}
		return domain.Horoscope{}, fmt.Errorf("%s: %w", op, err)
	}

	horoscope := result.(domain.Horoscope)

	if err := uc.cache.Set(ctx, cacheKey, horoscope); err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return domain.Horoscope{}, fmt.Errorf("%s: %w", op, err)
		}
		uc.log.Warn("Failed to set horoscope in redis", core_logger.Err(err))
	}
	uc.log.Debug("cachekey успешно сохранен в редис", slog.String("cachekey", cacheKey))

	return horoscope, nil
}
