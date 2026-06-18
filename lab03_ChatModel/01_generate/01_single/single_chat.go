package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 创建 ChatModel 实例。这是所有对话任务的第一步，后续所有交互复用此实例。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建失败: %v", err)
	}

	// 构建一次性的消息列表。System 消息设定 AI 的角色和行为边界，
	// User 消息是用户的具体提问。这是最简单的"一问一答"模式。
	messages := []*schema.Message{
		schema.SystemMessage("你是一个懂得哲学的程序员。"),
		schema.UserMessage("什么是存在主义？"),
	}

	// 调用 Generate 执行一次推理。Generate 是同步非流式接口，等待完整回复后返回。
	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Fatalf("生成失败: %v", err)
	}

	fmt.Printf("回答:\\n%s\\n", response.Content)
}
