package config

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
