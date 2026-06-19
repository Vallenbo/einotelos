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

	system := NewMultiAgentSystem(chatModel)

	fmt.Println("=== 示例 1: 软件开发任务 ===")
	task1 := "开发一个简单的待办事项管理应用"
	result1, err := system.ExecuteTask(ctx, task1)
	if err != nil {
		log.Printf("任务执行失败: %v", err)
	} else {
		fmt.Printf("\n任务完成！\n结果:\n%s\n", result1)
	}

	fmt.Println("\n=== 示例 2: 内容创作任务 ===")
	task2 := "为一家咖啡店写一篇营销文案"
	result2, err := system.ExecuteTask(ctx, task2)
	if err != nil {
		log.Printf("任务执行失败: %v", err)
	} else {
		fmt.Printf("\n任务完成！\n结果:\n%s\n", result2)
	}

	fmt.Println("\n=== 示例 3: 研究分析任务 ===")
	task3 := "分析人工智能在医疗领域的应用前景"
	result3, err := system.ExecuteTask(ctx, task3)
	if err != nil {
		log.Printf("任务执行失败: %v", err)
	} else {
		fmt.Printf("\n任务完成！\n结果:\n%s\n", result3)
	}
}
