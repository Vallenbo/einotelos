package llm

import (
	"context"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/einox/config"
)

// ChatModel 是底层模型的统一门面封装。
// 通过 config.LLMConfig.Provider 字段在 ARK 和 DeepSeek 之间切换，
// 对外暴露一致的 Generate / Stream / WithTools 接口。
type ChatModel struct {
	inner    model.ToolCallingChatModel
	provider string
}

// NewChatModel 创建 ChatModel 门面实例。
// 根据 cfg.Provider 选择底层实现：
//   - "ark":     火山引擎 ARK（自研 HTTP SSE 实现）
//   - "deepseek": eino-ext DeepSeek 组件
func NewChatModel(ctx context.Context, cfg *config.LLMConfig) (*ChatModel, error) {
	switch cfg.Provider {
	case "deepseek":
		inner, err := NewDeepSeekChatModel(ctx, cfg)
		if err != nil {
			return nil, err
		}
		return &ChatModel{inner: inner, provider: "deepseek"}, nil
	default:
		inner, err := NewARKChatModel(ctx, cfg)
		if err != nil {
			return nil, err
		}
		return &ChatModel{inner: inner, provider: "ark"}, nil
	}
}

// Generate 生成响应。
func (m *ChatModel) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return m.inner.Generate(ctx, messages, opts...)
}

// Stream 流式生成。
func (m *ChatModel) Stream(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return m.inner.Stream(ctx, messages, opts...)
}

// WithTools 返回一个绑定了工具的新 ChatModel 实例（不可变模式，无类型断言）。
func (m *ChatModel) WithTools(tools []*schema.ToolInfo) (*ChatModel, error) {
	newInner, err := m.inner.WithTools(tools)
	if err != nil {
		return nil, err
	}
	return &ChatModel{
		inner:    newInner,
		provider: m.provider,
	}, nil
}

// Inner 获取内部的 model.ToolCallingChatModel 实例。
// workflow 包需要通过此方法拿到原始接口，才能传给 Eino 的 compose.Chain / compose.Graph。
// 这是门面模式的常见折衷：对外暴露统一入口，对内提供灵活访问。
func (m *ChatModel) Inner() model.ToolCallingChatModel {
	return m.inner
}
