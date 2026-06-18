package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 创建 ChatModel 实例，后续所有对话复用同一实例，避免重复创建连接。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建失败: %v", err)
	}

	// 初始化对话历史，以 System 消息设定 AI 角色。messages 切片会在每次交互后 append，
	// 累积完整对话上下文，让模型能理解多轮对话的连贯性。
	messages := []*schema.Message{
		schema.SystemMessage("你是一个懂得哲学的程序员。"),
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("开始对话（输入 'exit' 退出）：")

	for {
		fmt.Print("\\n你: ")
		if !scanner.Scan() {
			break
		}

		userInput := strings.TrimSpace(scanner.Text())
		if userInput == "exit" {
			fmt.Println("再见！")
			break
		}

		if userInput == "" {
			continue
		}

		// 将用户输入追加到消息列表，构建完整的对话上下文。
		messages = append(messages, schema.UserMessage(userInput))

		// 调用 Generate，传入完整历史（包含 System + 之前所有轮次），保持对话记忆。
		response, err := chatModel.Generate(ctx, messages)
		if err != nil {
			log.Printf("生成失败: %v", err)
			continue
		}

		// 将 AI 回复也追加到历史中。这样下一轮用户输入时，模型能看到自己的上一轮回复，从而实现多轮连贯对话。
		messages = append(messages, response)

		fmt.Printf("\\nAI: %s\\n", response.Content)
	}
}
