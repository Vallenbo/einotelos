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

	fmt.Println("=== 示例 1: 图文结合的产品咨询 ===")
	productConsultation(ctx, chatModel)

	fmt.Println("\n=== 示例 2: 多图文档分析 ===")
	documentAnalysis(ctx, chatModel)

	fmt.Println("\n=== 示例 3: 图像编辑建议 ===")
	imageEditingSuggestions(ctx, chatModel)

	fmt.Println("\n=== 示例 4: 复杂的多模态工作流 ===")
	complexMultimodalWorkflow(ctx, chatModel)
}
