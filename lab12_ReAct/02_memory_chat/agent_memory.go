package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
)

func main() {
	ctx := context.Background()

	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建 ChatModel 实例失败: %v", err)
	}

	fmt.Println("=== 示例 1: 短期记忆（对话历史）===")
	demonstrateShortTermMemory(ctx, chatModel)

	fmt.Println("\n=== 示例 2: 长期记忆（持久化存储）===")
	demonstrateLongTermMemory(ctx, chatModel)

	fmt.Println("\n=== 示例 3: 语义记忆（向量检索）===")
	demonstrateSemanticMemory(ctx, chatModel)

	fmt.Println("\n=== 示例 4: 工作记忆（任务上下文）===")
	demonstrateWorkingMemory(ctx, chatModel)
}
