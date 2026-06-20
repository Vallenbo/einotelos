package config

// Config 应用配置的顶层结构体，按功能聚合子配置。
type Config struct {
	LLM      LLMConfig      `yaml:"llm"`      // LLM 模型提供商配置（ARK / DeepSeek）
	VectorDB VectorDBConfig `yaml:"vectordb"` // 向量数据库配置（目前仅 memory 模式）
	RAG      RAGConfig      `yaml:"rag"`      // RAG 检索参数（TopK、阈值、分块大小等）
}

// LLMConfig LLM 模型提供商配置。
// 通过 Provider 字段切换底层实现（ark / deepseek），同一套 Config 结构复用。
type LLMConfig struct {
	Provider       string `yaml:"provider"`        // 模型提供商：ark（火山引擎） / deepseek
	APIKey         string `yaml:"api_key"`         // API Key
	ChatModel      string `yaml:"chat_model"`      // 对话模型名（如 doubao-pro-32k / deepseek-v4-flash）
	EmbeddingModel string `yaml:"embedding_model"` // 向量模型名（仅 ark 支持，deepseek 使用 MockEmbedder）
	BaseURL        string `yaml:"base_url"`        // API 地址
}

// VectorDBConfig 向量数据库配置。
// Type 字段预留了切换后端的能力（memory → redis → vikingdb），但目前仅实现 memory。
type VectorDBConfig struct {
	Type string `yaml:"type"` // 存储类型：memory（内存）、redis、vikingdb
	Addr string `yaml:"addr"` // 数据库地址（memory 模式无需设置）
}

// RAGConfig RAG 检索参数。
// TopK 控制每次检索返回的最大文档数，ScoreThreshold 过滤低相似度结果。
type RAGConfig struct {
	TopK           int     `yaml:"top_k"`           // 检索结果数量上限
	ScoreThreshold float64 `yaml:"score_threshold"` // 相似度最低阈值（低于此值的结果会被丢弃）
	ChunkSize      int     `yaml:"chunk_size"`      // 文档分块大小（字符数）
	ChunkOverlap   int     `yaml:"chunk_overlap"`   // 相邻分块的重叠字符数（用于保持上下文连贯）
}
