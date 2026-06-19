// Package config 集中管理所有运行时配置。
// 从环境变量读取配置项（而非配置文件），原因：
// 1. API Key 等敏感信息不适合硬编码或提交到 Git
// 2. 环境变量是 12-Factor App 推荐的配置方式
// 3. 部署时修改配置无需重新构建
package config

import (
	"errors"
	"os"
)

// Load 从环境变量读取配置。
// 必须的变量：ARK_API_KEY
// 可选的变量：ARK_MODEL_NAME、ARK_EMBEDDING_MODEL、ARK_BASE_URL、VECTOR_DB_TYPE
// 缺失可选变量时会使用合理的默认值，降低上手门槛。
func Load() (*Config, error) {
	apiKey := os.Getenv("ARK_API_KEY")
	if apiKey == "" {
		return nil, errors.New("缺少环境变量 ARK_API_KEY")
	}

	chatModel := os.Getenv("ARK_MODEL_NAME")
	if chatModel == "" {
		chatModel = "doubao-pro-32k"
	}

	embeddingModel := os.Getenv("ARK_EMBEDDING_MODEL")
	if embeddingModel == "" {
		embeddingModel = "doubao-embedding"
	}

	return &Config{
		ARK: ARKConfig{
			APIKey:         apiKey,
			ChatModel:      chatModel,
			EmbeddingModel: embeddingModel,
			BaseURL:        getEnvOrDefault("ARK_BASE_URL", "https://ark.cn-beijing.volces.com/api/v3"),
		},
		VectorDB: VectorDBConfig{
			Type: getEnvOrDefault("VECTOR_DB_TYPE", "memory"),
			Addr: getEnvOrDefault("VECTOR_DB_ADDR", "localhost:6379"),
		},
		RAG: RAGConfig{
			TopK:           5,
			ScoreThreshold: 0.5,
			ChunkSize:      500,
			ChunkOverlap:   50,
		},
	}, nil
}

func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
