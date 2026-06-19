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

	agent := NewReActAgent(chatModel)

	fmt.Println("=== 示例 1: 数学问题求解 ===")
	question1 := "如果一个商店有 23 个苹果，卖出了 17 个，又进货 45 个，现在有多少个苹果？"
	answer1, err := agent.Solve(ctx, question1, 5)
	if err != nil {
		log.Printf("求解失败: %v", err)
	} else {
		fmt.Printf("\n最终答案: %s\n", answer1)
	}

	fmt.Println("\n=== 示例 2: 信息查询和推理 ===")
	question2 := "Python 是什么时候发布的？它的创始人是谁？这个人现在多大年纪？"
	answer2, err := agent.Solve(ctx, question2, 5)
	if err != nil {
		log.Printf("求解失败: %v", err)
	} else {
		fmt.Printf("\n最终答案: %s\n", answer2)
	}

	fmt.Println("\n=== 示例 3: 复杂的多步骤任务 ===")
	question3 := "帮我规划一个周末去北京旅游的行程，包括景点推荐、交通方式和预算估算。"
	answer3, err := agent.Solve(ctx, question3, 8)
	if err != nil {
		log.Printf("求解失败: %v", err)
	} else {
		fmt.Printf("\n最终答案: %s\n", answer3)
	}
}
