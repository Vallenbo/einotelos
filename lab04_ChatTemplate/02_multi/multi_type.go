package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 演示模板支持多种角色消息的组合。ChatTemplate 可以包含 System、User、Assistant 等任意角色，
	// 每条消息都会按顺序出现在最终列表中。AssistantMessage 还可以附带 ToolCall 数组，
	// 模拟模型在历史中发起过工具调用的情况。
	templatePrompt := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是{role}，你的专长是{expertise}"),
		schema.UserMessage("我的问题是：{question}"),
		schema.AssistantMessage("我理解了，让我思考一下...", []schema.ToolCall{}),
		schema.UserMessage("请详细说明"),
	)

	variables := map[string]any{
		"role":      "一位了解哲学的程序员",
		"expertise": "分析和取舍确定性问题",
		"question":  "在不确定的环境中，如何做出最佳决策？",
	}

	formatTemplatePrompt, err := templatePrompt.Format(ctx, variables)
	if err != nil {
		log.Fatalf("格式化失败: %v", err)
	}

	for i, msg := range formatTemplatePrompt {
		fmt.Printf("%d. [%s]\n   %s\n\n", i+1, msg.Role, msg.Content)
	}
}
