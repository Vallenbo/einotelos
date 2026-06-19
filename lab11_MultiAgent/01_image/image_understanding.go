package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/lab11_MultiAgent/00_common"
)

// ImageUnderstanding 演示 Eino 框架的图像理解能力——将图像作为多模态消息发送给 LLM 并获取分析结果。
// 这是多模态应用的基础，后续的视觉问答、文档分析等场景都建立在此模式之上。
func main() {
	ctx := context.Background()

	// 创建支持多模态的 ChatModel 实例。
	// 非多模态模型会忽略图像输入部分，传入图像消息不会报错但模型会无视它。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash", // 必须选择支持多模态的模型版本；非视觉模型无法处理图像输入
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建 ChatModel 实例失败: %v", err)
	}

	// 构建多模态消息：通过 UserInputMultiContent 同时传递文本和图像。
	// 图像支持 URL 和 Base64 两种方式——URL 对请求体积更友好，Base64 适合本地文件或无需外部网络的场景。
	imageURL := "https://example.com/sample-image.jpg" // 替换为实际的图像 URL

	messages := []*schema.Message{
		schema.SystemMessage("你是一个专业的图像分析助手，能够详细描述图像内容。"),
		{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{
				common.NewTextPart("请详细描述这张图片的内容，包括主要对象、场景、颜色和氛围。"), // 明确要求多维度描述，避免模型回答过于笼统
				common.NewImageURLPart(imageURL),
			},
		},
	}

	// Generate 将消息列表发送给 LLM 并等待完整回复。
	// 对于图像理解任务，Generate 而非 Stream 更适合首次分析——获取完整上下文后再做进一步交互。
	fmt.Println("正在分析图像...")
	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Fatalf("图像理解失败: %v", err)
	}

	// 打印模型对图像的理解结果，这是整个流程的核心产出。
	fmt.Printf("\n图像分析结果:\n%s\n", response.Content)

	// 展示 token 消耗统计——图像输入通常会消耗大量 tokens（图像被编码为 visual tokens），
	// 了解 token 消耗对成本控制和应用设计至关重要。
	if response.ResponseMeta != nil && response.ResponseMeta.Usage != nil {
		fmt.Printf("\nToken 使用统计:\n")
		fmt.Printf("  输入 Token: %d\n", response.ResponseMeta.Usage.PromptTokens)
		fmt.Printf("  输出 Token: %d\n", response.ResponseMeta.Usage.CompletionTokens)
		fmt.Printf("  总计 Token: %d\n", response.ResponseMeta.Usage.TotalTokens)
	}

	// 进阶示例：图像理解后的多轮追问，展示"首次分析→追问细节"的交互模式。
	// 图像只在第一轮发送，后续轮次复用模型对图像的"记忆"。
	fmt.Println("\n--- 进阶示例：基于图像的多轮对话 ---")
	multiRoundImageChat(ctx, chatModel, imageURL)
}

// multiRoundImageChat 演示基于同一图像的连续追问模式。
// 关键设计决策：图像只出现在第一轮消息中，后续轮次仅传入文本——模型会记住之前"看到"的图像内容。
func multiRoundImageChat(ctx context.Context, chatModel model.ToolCallingChatModel, imageURL string) {
	// 第一轮：发送图像并要求宽泛描述，为后续追问建立基础认知。
	messages := []*schema.Message{
		schema.SystemMessage("你是一个图像分析专家。"),
		{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{
				common.NewTextPart("这张图片中有什么？"),
				common.NewImageURLPart(imageURL),
			},
		},
	}

	response1, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("第一轮对话失败: %v", err)
		return
	}
	fmt.Printf("\n第一轮 - AI: %s\n", response1.Content)

	// 第二轮：基于第一轮的描述追问具体细节（颜色）。
	// 将 response1 追加到消息历史后发回，让模型知道这是"同一张图的追问"而非新问题。
	messages = append(messages, response1)
	messages = append(messages, schema.UserMessage("图片中的主要颜色是什么？"))

	response2, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("第二轮对话失败: %v", err)
		return
	}
	fmt.Printf("第二轮 - AI: %s\n", response2.Content)

	// 第三轮：进一步追问拍摄时间和场景推断。
	// 多轮追问逐步聚焦，模拟人类"先看整体→再问细节"的认知过程。
	messages = append(messages, response2)
	messages = append(messages, schema.UserMessage("能否估计图片的拍摄时间或场景？"))

	response3, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("第三轮对话失败: %v", err)
		return
	}
	fmt.Printf("第三轮 - AI: %s\n", response3.Content)
}
