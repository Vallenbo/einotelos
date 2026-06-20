package config

type LLMConfig struct {
	ApiKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
	BaseURL string `yaml:"base_url"`
}

type FAQConfig struct {
	TopK         int `yaml:"top_k"`
	ChunkSize    int `yaml:"chunk_size"`
	ChunkOverlap int `yaml:"chunk_overlap"`
	EmbedDim     int `yaml:"embed_dim"`
}

type MemoryConfig struct {
	MaxTurns int `yaml:"max_turns"`
}

type Config struct {
	LLM    LLMConfig    `yaml:"llm"`
	FAQ    FAQConfig    `yaml:"faq"`
	Memory MemoryConfig `yaml:"memory"`
}
