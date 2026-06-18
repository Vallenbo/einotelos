package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 第一步：创建 ChatTemplate。FString 模式支持 {var} 占位符，运行时 Format 自动替换。
	// 将提示词与变量分离的优势：提示词静态定义，变量动态注入，无需字符串拼接。
	template := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一个{role}"),
		schema.UserMessage("{question}"),
	)

	// 第二步：准备变量。使用 map[string]any 统一管理所有占位符的值。
	variables := map[string]any{
		"role":     "你是一个热爱运动的程序员。",
		"question": "你认为运动和工作哪个更重要？",
	}

	// 第三步：执行格式化。Format 将占位符替换为实际值并返回消息列表。
	messages, err := template.Format(ctx, variables)
	if err != nil {
		log.Fatalf("格式化失败: %v", err)
	}

	// 第四步：查看格式化后的消息，确认占位符已正确替换。
	fmt.Println("生成的消息:")
	for i, msg := range messages {
		fmt.Printf("%d. [%s] %s\\n", i+1, msg.Role, msg.Content)
	}

	// 第五步：将格式化后的消息传入 ChatModel 生成回复。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建模型失败: %v", err)
	}

	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Fatalf("生成失败: %v", err)
	}

	fmt.Printf("\\nAI 回答:\\n%s\\n", response.Content)
}
