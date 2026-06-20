package llm

import (
	"context"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj01_CustomerService/config"
)

type ChatModel struct {
	inner  model.ToolCallingChatModel
	config *config.LLMConfig
}

func NewChatModel(ctx context.Context, cfg *config.LLMConfig) (*ChatModel, error) {
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  cfg.ApiKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
	})
	if err != nil {
		return nil, err
	}
	return &ChatModel{
		inner:  chatModel,
		config: cfg,
	}, nil
}

func (m *ChatModel) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return m.inner.Generate(ctx, messages, opts...)
}

func (m *ChatModel) Inner() model.ToolCallingChatModel {
	return m.inner
}
