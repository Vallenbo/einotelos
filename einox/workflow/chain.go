// Package workflow 提供 Eino 工作流编排组件。
// Eino 提供两种工作流原语：Chain（线性链）和 Graph（有向图）。
// 本包分别展示这两种方式，并封装为 Builder 模式供 server 层调用。
//
// Chain 适合"流水线"场景：每个节点的输出是下一个节点的输入，没有分支。
// Graph 适合复杂场景：可以有分支、循环、多输入/多输出。
package workflow

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/einox/llm"
)

// ChainBuilder Chain 构建器。
// 使用 Builder 模式而非直接暴露 Chain 的 API，好处：
// 1. 隐藏 Chain 的构建细节
// 2. 提供 WithTemplate/WithTools 的链式调用
// 3. 编译（Compile）在 BuildSimpleChain/BuildToolChain 内部完成，调用方无需关心
type ChainBuilder struct {
	ctx       context.Context
	chatModel *llm.ChatModel
	tools     []tool.BaseTool
	template  *prompt.DefaultChatTemplate
}

func NewChainBuilder(ctx context.Context, chatModel *llm.ChatModel) *ChainBuilder {
	return &ChainBuilder{
		ctx:       ctx,
		chatModel: chatModel,
	}
}

func (b *ChainBuilder) WithTemplate(tpl *prompt.DefaultChatTemplate) *ChainBuilder {
	b.template = tpl
	return b
}

func (b *ChainBuilder) WithTools(tools []tool.BaseTool) *ChainBuilder {
	b.tools = tools
	return b
}

// BuildSimpleChain 构建简单对话链：模板 → 模型。
// 这是最基础的 Chain 用法——用户输入经过模板格式化后直接送入模型。
func (b *ChainBuilder) BuildSimpleChain() (compose.Runnable[map[string]any, *schema.Message], error) {
	chain := compose.NewChain[map[string]any, *schema.Message]()

	if b.template != nil {
		chain.AppendChatTemplate(b.template)
	}
	chain.AppendChatModel(b.chatModel.Inner())

	return chain.Compile(b.ctx)
}

// BuildToolChain 构建工具调用链：模板 → 模型 → 工具节点 → 提取结果 → 重新构建 prompt → 模型。
// 为什么需要两次调用模型：第一次让模型决定是否调用工具，第二次让模型基于工具结果生成最终回复。
// 这是 Function Calling 的标准模式——模型不直接执行工具，而是返回工具调用请求，由应用层执行。
func (b *ChainBuilder) BuildToolChain() (compose.Runnable[map[string]any, *schema.Message], error) {
	if len(b.tools) == 0 {
		return nil, fmt.Errorf("工具列表为空")
	}

	toolInfos := make([]*schema.ToolInfo, 0, len(b.tools))
	for _, t := range b.tools {
		info, err := t.Info(b.ctx)
		if err != nil {
			return nil, fmt.Errorf("获取工具信息失败: %w", err)
		}
		toolInfos = append(toolInfos, info)
	}

	if err := b.chatModel.BindTools(toolInfos); err != nil {
		return nil, fmt.Errorf("绑定工具失败: %w", err)
	}

	toolsNode, err := compose.NewToolNode(b.ctx, &compose.ToolsNodeConfig{
		Tools: b.tools,
	})
	if err != nil {
		return nil, fmt.Errorf("创建工具节点失败: %w", err)
	}

	extractToolResult := compose.TransformableLambda[[]*schema.Message, *schema.Message](
		func(ctx context.Context, input *schema.StreamReader[[]*schema.Message]) (*schema.StreamReader[*schema.Message], error) {
			return schema.StreamReaderWithConvert(input, func(msgs []*schema.Message) (*schema.Message, error) {
				if len(msgs) == 0 {
					return schema.UserMessage("工具未返回结果"), nil
				}

				var results []string
				for _, m := range msgs {
					if m != nil && m.Content != "" {
						results = append(results, m.Content)
					}
				}

				if len(results) == 0 {
					return schema.UserMessage("工具未返回有效结果"), nil
				}

				return schema.UserMessage("工具执行结果：\n" + results[0]), nil
			}), nil
		},
	)

	buildFinalPrompt := compose.TransformableLambda[*schema.Message, []*schema.Message](
		func(ctx context.Context, input *schema.StreamReader[*schema.Message]) (*schema.StreamReader[[]*schema.Message], error) {
			return schema.StreamReaderWithConvert(input, func(m *schema.Message) ([]*schema.Message, error) {
				return []*schema.Message{
					schema.SystemMessage("请根据工具返回的结果，用自然语言回答用户的问题。"),
					m,
				}, nil
			}), nil
		},
	)

	chain := compose.NewChain[map[string]any, *schema.Message]()

	if b.template != nil {
		chain.AppendChatTemplate(b.template)
	}

	chain.
		AppendChatModel(b.chatModel.Inner()).
		AppendToolsNode(toolsNode).
		AppendLambda(extractToolResult).
		AppendLambda(buildFinalPrompt).
		AppendChatModel(b.chatModel.Inner())

	return chain.Compile(b.ctx)
}

// RunChain 运行 Chain 的便捷函数。
func RunChain(ctx context.Context, chain compose.Runnable[map[string]any, *schema.Message], query string, history []*schema.Message) (*schema.Message, error) {
	return chain.Invoke(ctx, map[string]any{
		"query":   query,
		"history": history,
	})
}

// ToolResultExtractor 工具结果提取器。
type ToolResultExtractor struct{}

func (e *ToolResultExtractor) Extract(msgs []*schema.Message) string {
	var results []map[string]any

	for _, m := range msgs {
		if m == nil || m.Content == "" {
			continue
		}

		var data map[string]any
		if err := json.Unmarshal([]byte(m.Content), &data); err == nil {
			results = append(results, data)
		} else {
			results = append(results, map[string]any{"result": m.Content})
		}
	}

	if len(results) == 0 {
		return "无结果"
	}

	b, _ := json.MarshalIndent(results, "", "  ")
	return string(b)
}
