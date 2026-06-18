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

// Config 应用配置的顶层结构体，按功能聚合子配置。
type Config struct {
	ARK      ARKConfig      // 火山引擎 ARK 的 LLM 和 Embedding 配置
	VectorDB VectorDBConfig // 向量数据库配置（目前仅 memory 模式）
	RAG      RAGConfig      // RAG 检索参数（TopK、阈值、分块大小等）
}

// ARKConfig 火山引擎 ARK 模型相关配置。
// 对话模型和向量模型使用同一个 API Key，但模型名通常不同。
type ARKConfig struct {
	APIKey         string // 火山引擎 ARK 的 API Key
	ChatModel      string // 对话模型名（如 doubao-pro-32k）
	EmbeddingModel string // 向量模型名（如 doubao-embedding）
	BaseURL        string // API 地址，默认为火山引擎国内站
}

// VectorDBConfig 向量数据库配置。
// Type 字段预留了切换后端的能力（memory → redis → vikingdb），但目前仅实现 memory。
type VectorDBConfig struct {
	Type string // 存储类型：memory（内存）、redis、vikingdb
	Addr string // 数据库地址（memory 模式无需设置）
}

// RAGConfig RAG 检索参数。
// TopK 控制每次检索返回的最大文档数，ScoreThreshold 过滤低相似度结果。
type RAGConfig struct {
	TopK           int     // 检索结果数量上限
	ScoreThreshold float64 // 相似度最低阈值（低于此值的结果会被丢弃）
	ChunkSize      int     // 文档分块大小（字符数）
	ChunkOverlap   int     // 相邻分块的重叠字符数（用于保持上下文连贯）
}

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
