package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	setDefaults(cfg)

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func setDefaults(cfg *Config) {
	if cfg.LLM.Model == "" {
		cfg.LLM.Model = "deepseek-v4-flash"
	}
	if cfg.LLM.BaseURL == "" {
		cfg.LLM.BaseURL = "https://ai-chat.uimpcloud.com/v1"
	}
	if cfg.FAQ.TopK == 0 {
		cfg.FAQ.TopK = 3
	}
	if cfg.FAQ.ChunkSize == 0 {
		cfg.FAQ.ChunkSize = 500
	}
	if cfg.FAQ.ChunkOverlap == 0 {
		cfg.FAQ.ChunkOverlap = 50
	}
	if cfg.FAQ.EmbedDim == 0 {
		cfg.FAQ.EmbedDim = 64
	}
	if cfg.Memory.MaxTurns == 0 {
		cfg.Memory.MaxTurns = 10
	}
}

func validate(cfg *Config) error {
	if cfg.LLM.ApiKey == "" {
		return fmt.Errorf("llm.api_key 不能为空")
	}
	if cfg.LLM.ApiKey == "your-api-key-here" {
		return fmt.Errorf("请在 config.yaml 中配置有效的 api_key")
	}
	return nil
}
