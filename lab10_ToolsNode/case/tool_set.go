package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 1. 创建多个工具：计算器和时间查询。
	// 演示多个工具注册到同一个模型时的调度逻辑——LLM 会根据问题自动选择调用哪个工具。
	// 计算器工具：使用 utils.NewTool 快捷方式创建，适用于无需维持内部状态的纯函数工具。
	calculator := utils.NewTool(
		&schema.ToolInfo{
			Name: "calculator",
			Desc: "执行数学计算",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"expression": {
					Type:     "string",
					Desc:     "数学表达式，例如: 10 + 20",
					Required: true,
				},
			}),
		},
		func(ctx context.Context, params map[string]any) (string, error) {
			// 示例中简化为固定返回 30；实际应对 expression 做真正的表达式求值。
			return "30", nil
		},
	)

	// 时间工具：无需输入参数，LLM 只需识别用户意图即可触发。
	timeTool := utils.NewTool(
		&schema.ToolInfo{
			Name:        "get_time",
			Desc:        "获取当前时间",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{}),
		},
		func(ctx context.Context, params map[string]any) (string, error) {
			return time.Now().Format("2006-01-02 15:04:05"), nil
		},
	)

	// 2. 创建 ChatModel：需使用支持 Function Calling（工具调用）的模型。
	// DeepSeek 原生支持工具调用，LLM 会根据 toolInfos 决定何时、用哪个工具。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建模型失败: %v", err)
	}

	// 3. 创建 ToolsNode：ToolsNode 是 Eino 图中的一个节点，负责接收 LLM 返回的 ToolCall 并执行对应工具。
	// 它不关心工具的具体逻辑，只做路由和调度。
	toolsNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{
		Tools: []tool.BaseTool{calculator, timeTool},
	})
	if err != nil {
		log.Fatalf("创建 ToolsNode 失败: %v", err)
	}

	// 4. 获取工具信息列表：将工具的 schema 描述传给 LLM，LLM 才能理解工具有哪些参数。
	// 每个工具的 Info 方法描述了工具的名称、描述和参数 JSON Schema。
	calcInfo, err := calculator.Info(ctx)
	if err != nil {
		log.Fatalf("获取工具信息失败: %v", err)
	}
	timeInfo, err := timeTool.Info(ctx)
	if err != nil {
		log.Fatalf("获取工具信息失败: %v", err)
	}

	toolInfos := []*schema.ToolInfo{calcInfo, timeInfo}

	// 测试三个典型场景：需调用时间工具、需调用计算器、无需调用工具（纯对话）。
	// 覆盖"工具选择""参数生成""不调工具"三种决策路径。
	testCases := []string{
		"现在几点了？",
		"帮我计算 10 + 20 等于多少",
		"你好，请介绍一下你自己",
	}

	for i, question := range testCases {
		fmt.Printf("\\n========== 测试 %d ==========\\n", i+1)
		fmt.Printf("问题: %s\\n", question)

		messages := []*schema.Message{
			schema.UserMessage(question),
		}

		// 首次 Generate 时传入 toolInfos，LLM 自行判断是否需要调用工具。
		// 若需调用工具，response.ToolCalls 会有内容；否则直接返回文本回答。
		response, err := chatModel.Generate(ctx, messages,
			model.WithTools(toolInfos),
		)
		if err != nil {
			log.Printf("生成失败: %v", err)
			continue
		}

		fmt.Printf("AI 的决策:\\n")
		if len(response.ToolCalls) > 0 {
			for _, toolCall := range response.ToolCalls {
				fmt.Printf("  ✓ 使用工具: %s\\n", toolCall.Function.Name)
				fmt.Printf("  参数: %s\\n", toolCall.Function.Arguments)

				// 将 LLM 指定的 ToolCall 交给 ToolsNode 执行，返回工具的 JSON 结果。
				toolResult, err := toolsNode.Invoke(ctx, response)
				if err != nil {
					log.Printf("  工具执行失败: %v", err)
					continue
				}

				fmt.Printf("  结果: %+v\\n", toolResult)
			}
		} else {
			fmt.Printf("  ✓ 直接回答: %s\\n", response.Content)
		}
	}
}
