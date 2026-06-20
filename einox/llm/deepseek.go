package llm

import (
	"context"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/einox/config"
)

// DeepSeekChatModel 基于 eino-ext DeepSeek 组件的对话模型封装。
// 实现 model.ToolCallingChatModel 接口，可在 ChatModel 门面中与 ARKChatModel 无缝切换。
type DeepSeekChatModel struct {
	inner model.ToolCallingChatModel
}

// NewDeepSeekChatModel 创建 DeepSeekChatModel 实例。
func NewDeepSeekChatModel(ctx context.Context, cfg *config.LLMConfig) (*DeepSeekChatModel, error) {
	inner, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.ChatModel,
		BaseURL: cfg.BaseURL,
	})
	if err != nil {
		return nil, err
	}

	return &DeepSeekChatModel{inner: inner}, nil
}

// Generate 同步生成响应。
func (m *DeepSeekChatModel) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return m.inner.Generate(ctx, messages, opts...)
}

// Stream 流式生成响应。
func (m *DeepSeekChatModel) Stream(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return m.inner.Stream(ctx, messages, opts...)
}

// WithTools 返回绑定了工具的新实例（不可变模式）。
func (m *DeepSeekChatModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	newInner, err := m.inner.WithTools(tools)
	if err != nil {
		return nil, err
	}
	return &DeepSeekChatModel{inner: newInner}, nil
}
