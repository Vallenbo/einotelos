package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/lab11_MultiAgent/00_common"
)

// productConsultation 上传图片+提问+追问，模拟完整的产品咨询流程。
func productConsultation(ctx context.Context, chatModel model.ToolCallingChatModel) {
	productImageURL := "https://example.com/laptop.jpg"

	messages := []*schema.Message{
		schema.SystemMessage("你是一个专业的产品顾问，能够根据产品图片提供详细的咨询服务。"),
		{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{
				common.NewTextPart("我想了解这款笔记本电脑："),
				common.NewImageURLPart(productImageURL),
				common.NewTextPart("请告诉我：\n1. 这是什么品牌和型号？\n2. 主要配置如何？\n3. 适合什么用途？\n4. 大概的价格区间？"),
			},
		},
	}

	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("产品咨询失败: %v", err)
		return
	}

	fmt.Printf("产品顾问回复:\n%s\n", response.Content)

	// 追加历史后追问，保持对话连贯性。
	messages = append(messages, response)
	messages = append(messages, schema.UserMessage("这款笔记本和 MacBook Pro 相比有什么优缺点？"))

	response2, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("追问失败: %v", err)
		return
	}

	fmt.Printf("\n追问回复:\n%s\n", response2.Content)
}

// documentAnalysis 将多页文档图片一次性发送给模型，要求跨页总结。
func documentAnalysis(ctx context.Context, chatModel model.ToolCallingChatModel) {
	page1URL := "https://example.com/doc-page1.jpg"
	page2URL := "https://example.com/doc-page2.jpg"
	page3URL := "https://example.com/doc-page3.jpg"

	messages := []*schema.Message{
		schema.SystemMessage("你是一个文档分析专家，能够理解和总结多页文档的内容。"),
		{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{
				common.NewTextPart("这是一份技术文档的三页内容，请帮我总结主要内容："),
				common.NewImageURLPart(page1URL),
				common.NewImageURLPart(page2URL),
				common.NewImageURLPart(page3URL),
				common.NewTextPart("请提供：\n1. 文档的主题\n2. 关键技术点\n3. 重要的数据或图表\n4. 结论或建议"),
			},
		},
	}

	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("文档分析失败: %v", err)
		return
	}

	fmt.Printf("文档分析结果:\n%s\n", response.Content)
}

// imageEditingSuggestions 用户上传照片并请求摄影/修图方面的专业建议。
func imageEditingSuggestions(ctx context.Context, chatModel model.ToolCallingChatModel) {
	photoURL := "https://example.com/photo.jpg"

	messages := []*schema.Message{
		schema.SystemMessage("你是一个专业的摄影师和图像编辑专家。"),
		{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{
				common.NewTextPart("我拍了这张照片，但感觉不够理想："),
				common.NewImageURLPart(photoURL),
				common.NewTextPart("请给我一些改进建议：\n1. 构图方面\n2. 光线和色彩\n3. 后期处理建议\n4. 如何让照片更有吸引力"),
			},
		},
	}

	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("获取编辑建议失败: %v", err)
		return
	}

	fmt.Printf("图像编辑建议:\n%s\n", response.Content)
}

// complexMultimodalWorkflow 模拟"设计稿评审"的三轮交互工作流。
func complexMultimodalWorkflow(ctx context.Context, chatModel model.ToolCallingChatModel) {
	designV1URL := "https://example.com/design-v1.jpg"
	designV2URL := "https://example.com/design-v2.jpg"

	// 第一步：初稿评审
	messages := []*schema.Message{
		schema.SystemMessage("你是一个资深的 UI/UX 设计师，擅长评审和改进设计。"),
		{
			Role: schema.User,
			UserInputMultiContent: []schema.MessageInputPart{
				common.NewTextPart("这是我们 App 的首页设计初稿："),
				common.NewImageURLPart(designV1URL),
				common.NewTextPart("请从以下角度评审：\n1. 视觉层次\n2. 用户体验\n3. 色彩搭配\n4. 可访问性"),
			},
		},
	}

	response1, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("设计评审失败: %v", err)
		return
	}

	fmt.Printf("初始设计评审:\n%s\n", response1.Content)

	// 第二步：修改后版本对比
	messages = append(messages, response1)
	messages = append(messages, &schema.Message{
		Role: schema.User,
		UserInputMultiContent: []schema.MessageInputPart{
			common.NewTextPart("根据你的建议，我做了修改。这是新版本："),
			common.NewImageURLPart(designV2URL),
			common.NewTextPart("请对比两个版本，说明改进之处和还需要优化的地方。"),
		},
	})

	response2, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("版本对比失败: %v", err)
		return
	}

	fmt.Printf("\n版本对比分析:\n%s\n", response2.Content)

	// 第三步：最终优化建议
	messages = append(messages, response2)
	messages = append(messages, schema.UserMessage("基于当前版本，请给出最终的优化建议和实施优先级。"))

	response3, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("获取最终建议失败: %v", err)
		return
	}

	fmt.Printf("\n最终优化建议:\n%s\n", response3.Content)
}
