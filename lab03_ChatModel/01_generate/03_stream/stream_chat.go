package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 创建 ChatModel 实例，用于演示流式生成。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建失败: %v", err)
	}

	// 构建消息列表，与单轮对话相同。流式和非流式的区别仅在于调用方式，消息构造逻辑一致。
	messages := []*schema.Message{
		schema.SystemMessage("你是一个懂得哲学的程序员。"),
		schema.UserMessage("什么是存在主义？"),
	}

	// 流式生成：Stream 返回一个 Reader，可以逐块（chunk）消费模型输出，实现打字机效果。
	// 适用于需要实时展示回复的场景，如聊天 UI。
	stream, err := chatModel.Stream(ctx, messages)
	if err != nil {
		log.Fatalf("流式生成失败: %v", err)
	}
	// Stream 返回的 Reader 需要 Close 释放底层资源，用 defer 确保退出时清理。
	defer stream.Close()

	fmt.Print("AI 回复: ")

	// 逐块接收并实时打印，模拟打字机效果。
	// 使用 for 循环不断 Recv，直到收到 io.EOF 表示流结束。
	for {
		chunk, err := stream.Recv()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			log.Fatalf("接收失败: %v", err)
		}

		// 直接打印每个 chunk 的内容，用户看到的是逐字出现的效果。
		// 如果需要同时收集完整回复，可用 strings.Builder.WriteString(chunk.Content) 拼接。
		fmt.Print(chunk.Content)
	}

	fmt.Println("\n\n完成！")
}
