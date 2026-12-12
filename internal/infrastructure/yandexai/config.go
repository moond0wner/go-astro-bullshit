package yandexai

import (
	"fmt"
	"os"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	EndPoint              string `envconfig:"AI_ENDPOINT" required:"true"`
	APIKey                string `envconfig:"API_KEY" required:"true"`
	AIModel               string `envconfig:"MODEL" required:"true"`
	FolderID              string `envconfig:"FOLDER_ID" required:"true"`
	MaxConcurencyRequests int    `envconfig:"MAX_CONCURENCY_REQUESTS" required:"true"`
	Prompt                string
}

func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("YANDEX", &config); err != nil {
		return Config{}, fmt.Errorf("failed to load yandex llm config: %w", err)
	}

	promptFile := "SKILL.md"
	prompt, err := os.ReadFile(promptFile)
	if err != nil {
		return Config{}, fmt.Errorf("failed to load prompt from '%s' file: %w", promptFile, err)
	}
	config.Prompt = string(prompt)

	return config, err
}
