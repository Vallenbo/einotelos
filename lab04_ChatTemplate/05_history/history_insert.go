// File: history_insert.go
//
// 演示 MessagesPlaceholder 实现对话历史插入（History Injection）。
// 核心思路：
//   - 在 ChatTemplate 中用 MessagesPlaceholder("history", true) 标记历史插入点
//   - 调用 Format 时将 []*schema.Message 注入 "history" 变量
//   - 每轮对话后把 UserMessage + AI 回复追加到历史切片，实现连续记忆
//
// 相比手动拼接消息列表的方式，MessagesPlaceholder 将"历史插入位置"声明在
// 模板中，使得模板结构更清晰、历史管理与业务逻辑解耦。

package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 创建 ChatModel 实例，后续所有对话复用。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建失败: %v", err)
	}

	// 构建带历史插入点的 ChatTemplate：
	//   - SystemMessage 设定角色
	//   - MessagesPlaceholder 从变量 "history" 中读取 []*schema.Message，插入到此处
	//   - UserMessage 接收当前输入 {input}
	//
	// MessagesPlaceholder 的第二个参数为 true 表示"可选"——当 history 为空时跳过，
	// 不会报错。这样第一轮对话即使没有历史也能正常 Format。
	template := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一个懂得哲学的程序员。"),
		schema.MessagesPlaceholder("history", true),
		schema.UserMessage("{input}"),
	)

	// 维护对话历史切片。每轮结束后追加 UserMessage + AI 回复。
	history := []*schema.Message{}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("开始对话（输入 'exit' 退出）：")

	for {
		fmt.Print("\n你: ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "exit" {
			fmt.Println("再见！")
			break
		}
		if input == "" {
			continue
		}

		// 将当前输入和历史注入模板，生成完整消息列表。
		// Format 内部会按模板顺序拼接：
		//   SystemMessage + history（展开为多条消息）+ UserMessage(input)
		messages, err := template.Format(ctx, map[string]any{
			"history": history,
			"input":   input,
		})
		if err != nil {
			log.Fatalf("格式化失败: %v", err)
		}

		// 调用模型获取回复。
		response, err := chatModel.Generate(ctx, messages)
		if err != nil {
			log.Printf("生成失败: %v", err)
			continue
		}

		// 将本轮交互追加到历史，后续轮次能感知上下文。
		history = append(history, schema.UserMessage(input), response)

		fmt.Printf("AI: %s\n", response.Content)
	}
}
