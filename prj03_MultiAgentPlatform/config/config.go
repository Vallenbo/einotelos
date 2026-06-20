package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	cfg := &Config{
		LLM: LLMConfig{
			Model:   "deepseek-v4-flash",
			BaseURL: "https://ai-chat.uimpcloud.com/v1",
		},
		Executor: ExecutorConfig{
			MaxConcurrent: 3,
		},
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	return cfg, nil
}
