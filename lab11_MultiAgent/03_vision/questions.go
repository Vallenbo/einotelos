package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/lab11_MultiAgent/00_common"
)

// askQuestionsAboutImage 向模型发送同一图像的多个问题，复用相同的 chatModel 连接。
func askQuestionsAboutImage(ctx context.Context, chatModel model.ToolCallingChatModel, imageURL string, questions []string, systemPrompt string) {
	for i, question := range questions {
		messages := []*schema.Message{
			schema.SystemMessage(systemPrompt),
			{
				Role: schema.User,
				UserInputMultiContent: []schema.MessageInputPart{
					common.NewTextPart(question),
					common.NewImageURLPart(imageURL),
				},
			},
		}

		response, err := chatModel.Generate(ctx, messages)
		if err != nil {
			log.Printf("问题 %d 处理失败: %v", i+1, err)
			continue
		}

		fmt.Printf("\nQ%d: %s\n", i+1, question)
		fmt.Printf("A%d: %s\n", i+1, response.Content)
	}
}

// compareImages 将两张图像放入同一消息中，让模型同时"看到"两者并比较。
func compareImages(ctx context.Context, chatModel model.ToolCallingChatModel) {
	image1URL := "https://example.com/image1.jpg"
	image2URL := "https://example.com/image2.jpg"

	messages := []*schema.Message{
		schema.SystemMessage("你是一个图像比较专家，能够分析和比较多张图片的异同。"),
		{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{
				common.NewTextPart("请比较这两张图片，说明它们的相似之处和不同之处："),
				common.NewImageURLPart(image1URL),
				common.NewImageURLPart(image2URL),
			},
		},
	}

	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("图像比较失败: %v", err)
		return
	}

	fmt.Printf("\n图像比较结果:\n%s\n", response.Content)
}
