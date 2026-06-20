// Package config 集中管理所有运行时配置。
// 从 YAML 配置文件读取配置项，原因：
// 1. YAML 可读性高，结构化配置一目了然
// 2. 支持丰富的默认值，降低上手门槛
// 3. 便于复用：不同环境使用不同的 yaml 文件
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Load 从 YAML 配置文件读取配置。
// path 为配置文件路径（如 "config.yaml"）。
// YAML 中未设置的字段将使用合理的默认值。
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	cfg := &Config{
		LLM: LLMConfig{
			Provider:       "ark",
			ChatModel:      "doubao-pro-32k",
			EmbeddingModel: "doubao-embedding",
			BaseURL:        "https://ark.cn-beijing.volces.com/api/v3",
		},
		VectorDB: VectorDBConfig{
			Type: "memory",
			Addr: "localhost:6379",
		},
		RAG: RAGConfig{
			TopK:           5,
			ScoreThreshold: 0.5,
			ChunkSize:      500,
			ChunkOverlap:   50,
		},
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	if cfg.LLM.APIKey == "" || cfg.LLM.APIKey == "your-api-key-here" {
		return nil, fmt.Errorf("请在配置文件 %s 中设置有效的 llm.api_key", path)
	}

	if cfg.LLM.Provider == "deepseek" {
		if cfg.LLM.ChatModel == "doubao-pro-32k" {
			cfg.LLM.ChatModel = "deepseek-v4-flash"
		}
		if cfg.LLM.BaseURL == "https://ark.cn-beijing.volces.com/api/v3" {
			cfg.LLM.BaseURL = "https://ai-chat.uimpcloud.com/v1"
		}
	}

	return cfg, nil
}
