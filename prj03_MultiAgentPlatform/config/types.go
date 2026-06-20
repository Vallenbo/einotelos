package config

type LLMConfig struct {
	ApiKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
	BaseURL string `yaml:"base_url"`
}

type ExecutorConfig struct {
	MaxConcurrent int `yaml:"max_concurrent"`
}

type Config struct {
	LLM      LLMConfig      `yaml:"llm"`
	Executor ExecutorConfig `yaml:"executor"`
}
