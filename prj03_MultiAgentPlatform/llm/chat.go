package llm

import (
	"context"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/config"
)

type ChatModel struct {
	inner *deepseek.ChatModel
}

func NewChatModel(ctx context.Context, cfg *config.LLMConfig) (*ChatModel, error) {
	inner, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  cfg.ApiKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
	})
	if err != nil {
		return nil, err
	}
	return &ChatModel{inner: inner}, nil
}

func (m *ChatModel) Generate(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	return m.inner.Generate(ctx, messages)
}
