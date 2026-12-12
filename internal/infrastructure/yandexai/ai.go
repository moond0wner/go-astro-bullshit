package yandexai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/moond0wner/go-astro-bullshit/internal/domain"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/responses"
)

var (
	ErrInvalidJSON = errors.New("yandex ai returned invalid JSON")
)

type YandexAIClient struct {
	client openai.Client
	log    *slog.Logger
	cfg    Config
	model  string
}

func NewClient(cfg Config, log *slog.Logger) *YandexAIClient {
	client := openai.NewClient(
		option.WithAPIKey(cfg.APIKey),
		option.WithBaseURL(cfg.EndPoint+"/v1"),
		option.WithProject(cfg.FolderID),
		option.WithRequestTimeout(200*time.Second),
		option.WithMaxRetries(0),
	)

	model := fmt.Sprintf("gpt://%s/%s", cfg.FolderID, cfg.AIModel)

	return &YandexAIClient{
		client: client,
		log:    log,
		cfg:    cfg,
		model:  model,
	}
}

type astroResponse struct {
	Zodiac          string `json:"zodiac"`
	Advice          string `json:"advice"`
	ProdCrashRisk   string `json:"prod_crash_risk"`
	LuckyHTTPStatus string `json:"lucky_http_status"`
	KarmicStack     string `json:"karmic_stack"`
}

func (c *YandexAIClient) AIOutput(ctx context.Context, input string) (domain.Horoscope, error) {
	op := "YandexAICLient.AIOutput"

	aiResponse, err := c.client.Responses.New(ctx, responses.ResponseNewParams{
		Model:        c.model,
		Instructions: openai.String(c.cfg.Prompt),
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String(input),
		},
		Tools: []responses.ToolUnionParam{
			{
				OfWebSearchPreview: &responses.WebSearchToolParam{
					Type: "web_search_preview",
				},
			},
		},
		Temperature:     openai.Float(0.8),
		MaxOutputTokens: openai.Int(2000),
	})
	if err != nil {
		c.log.Error("Ошибка при создании ответа", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
		return domain.Horoscope{}, fmt.Errorf("%s: %w", op, err)
	}

	raw := strings.TrimSpace(aiResponse.OutputText())
	cleanJSON := extractJSON(raw)

	if cleanJSON == "" {
		return domain.Horoscope{}, fmt.Errorf("%s: %w", op, ErrInvalidJSON)
	}

	var jsonResponse astroResponse
	if err := json.Unmarshal([]byte(cleanJSON), &jsonResponse); err != nil {
		c.log.Error("Error parsing raw text to JSON", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
		c.log.Error("AI returned invalid JSON, using fallback", slog.String("raw", raw))
		return domain.Horoscope{
			Zodiac:          "Неизвестно",
			Advice:          "Ретроградный Меркурий сломал парсер JSON. Звезды советуют перезагрузить сервер и попробовать снова.",
			ProdCrashRisk:   "99%",
			LuckyHTTPStatus: "500 Internal Server Error",
			KarmicStack:     "Невалидный JSON, YandexGPT и боль",
		}, ErrInvalidJSON
	}

	return domain.Horoscope{
		Zodiac:          jsonResponse.Zodiac,
		Advice:          jsonResponse.Advice,
		ProdCrashRisk:   jsonResponse.ProdCrashRisk,
		LuckyHTTPStatus: jsonResponse.LuckyHTTPStatus,
		KarmicStack:     jsonResponse.KarmicStack,
	}, nil
}

func extractJSON(raw string) string {
	raw = strings.TrimSpace(raw)

	start := strings.Index(raw, "{")
	if start == -1 {
		return ""
	}
	end := strings.LastIndex(raw, "}")
	if end == -1 || end < start {
		return ""
	}
	return raw[start : end+1]
}
