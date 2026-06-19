package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/lab11_MultiAgent/00_common"
)

// streamingMultimodalChat 流式输出在多模态场景下的使用方式。
// 流式输出对用户体验至关重要——用户无需等待完整生成，可边看结果边思考后续提问。
func streamingMultimodalChat(ctx context.Context, chatModel model.ToolCallingChatModel) {
	imageURL := "https://example.com/complex-scene.jpg"

	messages := []*schema.Message{
		schema.SystemMessage("你是一个详细的场景描述专家。"),
		{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{
				common.NewTextPart("请详细描述这个场景，包括所有细节："),
				common.NewImageURLPart(imageURL),
			},
		},
	}

	fmt.Println("开始流式生成响应...")

	stream, err := chatModel.Stream(ctx, messages)
	if err != nil {
		log.Printf("启动流式生成失败: %v", err)
		return
	}
	defer stream.Close()

	for {
		chunk, err := stream.Recv()
		if err != nil {
			break
		}
		fmt.Print(chunk.Content)
	}
	fmt.Println()
}
