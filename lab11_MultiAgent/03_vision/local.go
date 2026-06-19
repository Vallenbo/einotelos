package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/lab11_MultiAgent/00_common"
)

// useLocalImage 使用本地图像（而非远程 URL）进行视觉理解。
// 本地图像需读取二进制数据后转为 Base64 编码，并添加 data:image/...;base64, 前缀。
func useLocalImage(ctx context.Context, chatModel model.ToolCallingChatModel, imagePath string) {
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		log.Printf("读取图像文件失败: %v", err)
		return
	}

	base64Image := fmt.Sprintf("data:image/jpeg;base64,%s", imageData)

	messages := []*schema.Message{
		schema.SystemMessage("你是一个图像分析助手。"),
		{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{
				common.NewTextPart("请描述这张图片。"),
				common.NewImageURLPart(base64Image),
			},
		},
	}

	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("处理本地图像失败: %v", err)
		return
	}

	fmt.Printf("本地图像分析结果:\n%s\n", response.Content)
}
