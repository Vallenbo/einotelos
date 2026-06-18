package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

// generateWithRetry 封装带重试的模型调用。使用指数退避策略，
// 因为网络错误和限流通常是瞬时的，等待一段时间后重试成功率更高。
// maxRetries 控制最大尝试次数，避免无限重试耗尽资源。
func generateWithRetry(ctx context.Context, chatModel *deepseek.ChatModel, messages []*schema.Message, maxRetries int) (*schema.Message, error) {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		response, err := chatModel.Generate(ctx, messages)
		if err == nil {
			return response, nil
		}

		lastErr = err
		log.Printf("尝试 %d/%d 失败: %v", i+1, maxRetries, err)

		// 指数退避：1s, 2s, 4s... 避免重试风暴
		if i < maxRetries-1 {
			backoff := time.Duration(1<<uint(i)) * time.Second
			log.Printf("等待 %v 后重试...", backoff)
			time.Sleep(backoff)
		}
	}

	return nil, fmt.Errorf("重试 %d 次后仍然失败: %w", maxRetries, lastErr)
}

func main() {
	ctx := context.Background()

	// 创建 Deepseek ChatModel 实例。设置 Timeout 字段告诉底层 HTTP 客户端"等待多久就放弃"，
	// 避免网络问题导致协程永久阻塞。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
		Timeout: 30 * time.Second,
	})
	if err != nil {
		log.Fatalf("创建失败: %v", err)
	}

	messages := []*schema.Message{
		schema.UserMessage("你好"),
	}

	// 调用带重试的生成函数。设置最大 3 次重试，平衡成功率与延迟。
	response, err := generateWithRetry(ctx, chatModel, messages, 3)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Fatalf("请求超时")
		}
		log.Fatalf("生成失败: %v", err)
	}

	fmt.Printf("成功! 回答: %s\\n", response.Content)
}
