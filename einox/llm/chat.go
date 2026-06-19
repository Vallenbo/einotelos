package llm

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/einox/config"
)

// ChatModel 是 ARKChatModel 的门面封装。
// 为什么需要门面：
// 1. 统一构造入口：server 层只需调用 NewChatModel 即可获得可用实例
// 2. 隐藏实现细节：server 层不需要关心底层用的是 ARK、OpenAI 还是其他提供商
// 3. Inner() 方法供 workflow 包获取原始 model.ToolCallingChatModel 接口（Eino 的 compose.Chain/Graph 需要）
type ChatModel struct {
	inner  model.ToolCallingChatModel
	config *config.ARKConfig
}

// NewChatModel 创建 ChatModel 门面实例。
// 内部使用 ARKChatModel 作为实际实现。
func NewChatModel(ctx context.Context, cfg *config.ARKConfig) (*ChatModel, error) {
	chatModel, err := NewARKChatModel(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &ChatModel{
		inner:  chatModel,
		config: cfg,
	}, nil
}

// Generate 生成响应。
func (m *ChatModel) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return m.inner.Generate(ctx, messages, opts...)
}

// Stream 流式生成。
func (m *ChatModel) Stream(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return m.inner.Stream(ctx, messages, opts...)
}

// WithTools 返回一个绑定了工具的新 ChatModel 实例。

func (m *ChatModel) WithTools(tools []*schema.ToolInfo) (*ChatModel, error) {
	newInner, err := m.inner.WithTools(tools)
	if err != nil {
		return nil, err
	}
	newModel, ok := newInner.(*ARKChatModel)
	if !ok {
		return nil, fmt.Errorf("inner model type assertion failed")
	}
	return &ChatModel{
		inner:  newModel,
		config: m.config,
	}, nil
}

// Inner 获取内部的 model.ToolCallingChatModel 实例。
// workflow 包需要通过此方法拿到原始接口，才能传给 Eino 的 compose.Chain / compose.Graph。
// 这是门面模式的常见折衷：对外暴露统一入口，对内提供灵活访问。
func (m *ChatModel) Inner() model.ToolCallingChatModel {
	return m.inner
}
