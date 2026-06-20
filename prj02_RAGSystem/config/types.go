package config

type LLMConfig struct {
	ApiKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
	BaseURL string `yaml:"base_url"`
}

type IngestConfig struct {
	ChunkSize    int `yaml:"chunk_size"`
	ChunkOverlap int `yaml:"chunk_overlap"`
	EmbedDim     int `yaml:"embed_dim"`
}

type RetrieveConfig struct {
	TopK      int     `yaml:"top_k"`
	Threshold float64 `yaml:"threshold"`
}

type RerankConfig struct {
	TopN int `yaml:"top_n"`
}

type RewriteConfig struct {
	Enabled     bool `yaml:"enabled"`
	HydeEnabled bool `yaml:"hyde_enabled"`
}

type Config struct {
	LLM      LLMConfig      `yaml:"llm"`
	Ingest   IngestConfig   `yaml:"ingest"`
	Retrieve RetrieveConfig `yaml:"retrieve"`
	Rerank   RerankConfig   `yaml:"rerank"`
	Rewrite  RewriteConfig  `yaml:"rewrite"`
}
