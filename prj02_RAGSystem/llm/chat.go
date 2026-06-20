package llm

import (
	"context"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/config"
)

type ChatModel struct {
	model *deepseek.ChatModel
}

func NewChatModel(ctx context.Context, cfg *config.LLMConfig) (*ChatModel, error) {
	model, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  cfg.ApiKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
	})
	if err != nil {
		return nil, err
	}
	return &ChatModel{model: model}, nil
}

func (c *ChatModel) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return c.model.Generate(ctx, messages, opts...)
}
