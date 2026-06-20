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

	cfg := &Config{
		LLM: LLMConfig{
			Model:   "deepseek-v4-flash",
			BaseURL: "https://ai-chat.uimpcloud.com/v1",
		},
		Ingest: IngestConfig{
			ChunkSize:    500,
			ChunkOverlap: 50,
			EmbedDim:     128,
		},
		Retrieve: RetrieveConfig{
			TopK:      5,
			Threshold: 0.3,
		},
		Rerank: RerankConfig{
			TopN: 3,
		},
		Rewrite: RewriteConfig{
			Enabled:     true,
			HydeEnabled: true,
		},
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return cfg, nil
}
