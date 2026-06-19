package workflow

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/einox/llm"
)

// GraphBuilder Graph 构建器。
// 与 ChainBuilder 相似的 Builder 模式，但构建的是 Graph 而非 Chain。
// Graph 的优势：支持命名节点和显式边，可以可视化工作流拓扑。
type GraphBuilder struct {
	ctx       context.Context
	chatModel *llm.ChatModel
	tools     []tool.BaseTool
	template  *prompt.DefaultChatTemplate
}

func NewGraphBuilder(ctx context.Context, chatModel *llm.ChatModel) *GraphBuilder {
	return &GraphBuilder{
		ctx:       ctx,
		chatModel: chatModel,
	}
}

func (b *GraphBuilder) WithTemplate(tpl *prompt.DefaultChatTemplate) *GraphBuilder {
	b.template = tpl
	return b
}

func (b *GraphBuilder) WithTools(tools []tool.BaseTool) *GraphBuilder {
	b.tools = tools
	return b
}

// BuildToolGraph 构建工具调用图。
// 与 BuildToolChain 实现相同的功能，但使用 Graph API。
// 节点用 const 命名，边显式连接（AddEdge），拓扑结构一目了然。
func (b *GraphBuilder) BuildToolGraph() (compose.Runnable[map[string]any, *schema.Message], error) {
	if len(b.tools) == 0 {
		return nil, fmt.Errorf("工具列表为空")
	}

	toolInfos := make([]*schema.ToolInfo, 0, len(b.tools))
	for _, t := range b.tools {
		info, err := t.Info(b.ctx)
		if err != nil {
			return nil, err
		}
		toolInfos = append(toolInfos, info)
	}

	newChatModel, err := b.chatModel.WithTools(toolInfos)
	if err != nil {
		return nil, err
	}
	b.chatModel = newChatModel

	toolsNode, err := compose.NewToolNode(b.ctx, &compose.ToolsNodeConfig{
		Tools: b.tools,
	})
	if err != nil {
		return nil, err
	}

	g := compose.NewGraph[map[string]any, *schema.Message]()

	const (
		nodePrompt      = "prompt"
		nodeChat        = "chat"
		nodeTools       = "tools"
		nodeExtract     = "extract"
		nodeBuildPrompt = "build_prompt"
		nodeFinalChat   = "final_chat"
	)

	extractLambda := compose.TransformableLambda[[]*schema.Message, *schema.Message](
		func(ctx context.Context, input *schema.StreamReader[[]*schema.Message]) (*schema.StreamReader[*schema.Message], error) {
			return schema.StreamReaderWithConvert(input, func(msgs []*schema.Message) (*schema.Message, error) {
				var content string
				for _, m := range msgs {
					if m != nil && m.Content != "" {
						content += m.Content + "\n"
					}
				}
				if content == "" {
					content = "工具未返回结果"
				}
				return schema.UserMessage("工具执行结果：\n" + content), nil
			}), nil
		},
	)

	buildPromptLambda := compose.TransformableLambda[*schema.Message, []*schema.Message](
		func(ctx context.Context, input *schema.StreamReader[*schema.Message]) (*schema.StreamReader[[]*schema.Message], error) {
			return schema.StreamReaderWithConvert(input, func(m *schema.Message) ([]*schema.Message, error) {
				return []*schema.Message{
					schema.SystemMessage("请根据工具返回的结果，用自然语言总结并回答用户的问题。"),
					m,
				}, nil
			}), nil
		},
	)

	if b.template != nil {
		_ = g.AddChatTemplateNode(nodePrompt, b.template)
	}
	_ = g.AddChatModelNode(nodeChat, b.chatModel.Inner())
	_ = g.AddToolsNode(nodeTools, toolsNode)
	_ = g.AddLambdaNode(nodeExtract, extractLambda)
	_ = g.AddLambdaNode(nodeBuildPrompt, buildPromptLambda)
	_ = g.AddChatModelNode(nodeFinalChat, b.chatModel.Inner())

	if b.template != nil {
		_ = g.AddEdge(compose.START, nodePrompt)
		_ = g.AddEdge(nodePrompt, nodeChat)
	} else {
		_ = g.AddEdge(compose.START, nodeChat)
	}
	_ = g.AddEdge(nodeChat, nodeTools)
	_ = g.AddEdge(nodeTools, nodeExtract)
	_ = g.AddEdge(nodeExtract, nodeBuildPrompt)
	_ = g.AddEdge(nodeBuildPrompt, nodeFinalChat)
	_ = g.AddEdge(nodeFinalChat, compose.END)

	return g.Compile(b.ctx)
}

// BuildRAGGraph 构建 RAG 图：检索节点 → 模板 → 模型。
// 比 Chain 更适合 RAG 场景，因为可以在图中插入一个"检索"lambda 节点，
// 而 Chain 需要在外部先检索再传入——Graph 可以让流程更内聚。
func (b *GraphBuilder) BuildRAGGraph(retriever func(context.Context, string) (string, error)) (compose.Runnable[map[string]any, *schema.Message], error) {
	g := compose.NewGraph[map[string]any, *schema.Message]()

	const (
		nodeRetrieve = "retrieve"
		nodePrompt   = "prompt"
		nodeChat     = "chat"
	)

	retrieveLambda := compose.InvokableLambda(
		func(ctx context.Context, input map[string]any) (map[string]any, error) {
			query, _ := input["query"].(string)
			context, err := retriever(ctx, query)
			if err != nil {
				return nil, err
			}
			input["context"] = context
			return input, nil
		},
	)

	ragTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage(`你是一个基于知识库的问答助手。请根据提供的参考资料回答用户问题。

参考资料：
{context}

---
回答原则：
1. 优先使用参考资料中的信息
2. 如果参考资料不足，请明确说明
3. 不要编造信息`),
		schema.MessagesPlaceholder("history", true),
		schema.UserMessage("{query}"),
	)

	_ = g.AddLambdaNode(nodeRetrieve, retrieveLambda)
	_ = g.AddChatTemplateNode(nodePrompt, ragTemplate)
	_ = g.AddChatModelNode(nodeChat, b.chatModel.Inner())

	_ = g.AddEdge(compose.START, nodeRetrieve)
	_ = g.AddEdge(nodeRetrieve, nodePrompt)
	_ = g.AddEdge(nodePrompt, nodeChat)
	_ = g.AddEdge(nodeChat, compose.END)

	return g.Compile(b.ctx)
}

// RunGraph 运行 Graph 的便捷函数。
func RunGraph(ctx context.Context, graph compose.Runnable[map[string]any, *schema.Message], input map[string]any) (*schema.Message, error) {
	return graph.Invoke(ctx, input)
}
