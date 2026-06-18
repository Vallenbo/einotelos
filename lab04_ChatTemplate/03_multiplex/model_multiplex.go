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
	templates := &PromptTemplates{}

	// 创建 ChatModel。不同模板复用一个模型实例，避免重复建立连接的开销。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建模型失败: %v", err)
	}

	// 三个示例共用同一个模型的 Generate 调用，但传入不同模板 Format 生成的消息列表。
	// 这种"模板切换"模式适用同时提供多种 AI 功能的系统。

	// 示例1: 翻译模板
	fmt.Println("===== 翻译示例 =====")
	translatorTemplate := templates.Translator("中文", "英文")
	messages, _ := translatorTemplate.Format(ctx, map[string]any{
		"text": "Eino 是一个强大的 AI 开发框架",
	})
	response, _ := chatModel.Generate(ctx, messages)
	fmt.Printf("翻译结果: %s\n\n", response.Content)

	// 示例2: 代码审查模板
	fmt.Println("===== 代码审查示例 =====")
	reviewerTemplate := templates.CodeReviewer("Go")
	messages, _ = reviewerTemplate.Format(ctx, map[string]any{
		"language": "go",
		"code": `func add(a, b int) int {
	return a + b
}`,
	})
	response, _ = chatModel.Generate(ctx, messages)
	fmt.Printf("审查结果:\n%s\n\n", response.Content)

	// 示例3: 面试官模板
	fmt.Println("===== 面试官示例 =====")
	interviewerTemplate := templates.TechInterviewer("Go后端开发", "中级")
	messages, _ = interviewerTemplate.Format(ctx, map[string]any{
		"answer": "goroutine 是 Go 语言的轻量级线程，由 Go 运行时管理",
	})
	response, _ = chatModel.Generate(ctx, messages)
	fmt.Printf("面试官反馈:\n%s\n\n", response.Content)
}
