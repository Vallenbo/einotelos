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

// MultimodalChat 演示图文混合的多模态对话——在同一轮对话中交错包含文本和图像。
// 与纯视觉问答不同，多模态对话强调"文本+图像"的交替组合方式，更接近真实交互场景。
func main() {
	ctx := context.Background()

	// 创建支持多模态输入的 ChatModel 实例。
	// 非多模态模型会忽略 UserInputMultiContent 中的图像部分，导致视觉功能失效。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建 ChatModel 实例失败: %v", err)
	}

	// 示例 1：图文结合的产品咨询——用户上传产品图片并追问对比信息。
	// 展示如何在同一轮消息中混合文本和图像，并在后续轮次中引用对话历史继续提问。
	fmt.Println("=== 示例 1: 图文结合的产品咨询 ===")
	productConsultation(ctx, chatModel)

	// 示例 2：多图文档分析——将多页文档图片一次性发给模型。
	// 相比逐页发送，批量发送允许模型跨页面关联信息，理解文档的整体结构。
	fmt.Println("\n=== 示例 2: 多图文档分析 ===")
	documentAnalysis(ctx, chatModel)

	// 示例 3：图像编辑建议——用户上传照片并请求专业性指导意见。
	// 此场景需要模型同时具备视觉理解能力和专业领域知识（摄影/修图）。
	fmt.Println("\n=== 示例 3: 图像编辑建议 ===")
	imageEditingSuggestions(ctx, chatModel)

	// 示例 4：复杂的多模态工作流——三阶段的"设计稿评审"流程。
	// 通过多轮对话保持上下文，模拟真实的"初稿评审→修改→终审"协作过程。
	fmt.Println("\n=== 示例 4: 复杂的多模态工作流 ===")
	complexMultimodalWorkflow(ctx, chatModel)
}

// productConsultation 演示"上传图片+提问+追问题"的完整产品咨询流程。
// 追加 messages 到历史而不重建，是为了保持对话上下文，让模型能引用之前的讨论。
func productConsultation(ctx context.Context, chatModel model.ChatModel) {
	productImageURL := "https://example.com/laptop.jpg"

	// 构建 UserInputMultiContent：通过 common.NewTextPart 和 NewImageURLPart 构造图文交错的消息。
	// 消息中文本和图像的出现顺序很重要——先给图片再提问，模型理解更准确。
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

	// 将模型上一步的回答追加到历史后继续提问，保持对话连贯性。
	// Eino 的消息列表就是"记忆"，不需要额外的存储层。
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
// 如果逐页发送，模型会丢失跨页关系，影响对文档整体结构的理解。
func documentAnalysis(ctx context.Context, chatModel model.ChatModel) {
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
// 需要模型同时具备视觉理解和领域知识，是多模态与专家知识结合的代表性场景。
func imageEditingSuggestions(ctx context.Context, chatModel model.ChatModel) {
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

// complexMultimodalWorkflow 模拟"设计稿评审"的多轮交互工作流。
// 三轮对话共享同一份 messages 历史，模拟真实团队的评审迭代过程。
func complexMultimodalWorkflow(ctx context.Context, chatModel model.ChatModel) {
	// 设计评审工作流分三步：初评→修改→对比。每一步都基于上一步的结论继续推进，
	// 模拟真实产品团队中"设计师→评审→修改→再评审"的协作模式。

	designV1URL := "https://example.com/design-v1.jpg"
	designV2URL := "https://example.com/design-v2.jpg"

	// 第一步：将设计稿初稿发给模型，从视觉层次、用户体验、色彩、可访问性四个维度评审。
	// 这四个维度是 Nielsen 可用性启发式评估的核心框架。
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

	// 第二步：用户基于初评反馈做了修改后上传新版本，让模型做前后对比分析。
	// 通过将两版图像同时放入消息，模型能直接比较差异而无需依赖记忆。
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

	// 第三步：在已迭代两轮的基础上，请求最终优化建议和实施优先级排序。
	messages = append(messages, response2)
	messages = append(messages, schema.UserMessage("基于当前版本，请给出最终的优化建议和实施优先级。"))

	response3, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Printf("获取最终建议失败: %v", err)
		return
	}

	fmt.Printf("\n最终优化建议:\n%s\n", response3.Content)
}

// streamingMultimodalChat 展示流式输出在多模态场景下的使用方式。
// 流式输出对用户体验至关重要——用户无需等待完整生成，可边看结果边思考后续提问。
func streamingMultimodalChat(ctx context.Context, chatModel model.ChatModel) {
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

	// Stream 方法返回一个可 Recv 的迭代器，逐块接收模型生成的文本。
	// 流式模式在视觉任务中尤其重要——图像理解通常需要更长推理时间。
	fmt.Println("开始流式生成响应...")

	stream, err := chatModel.Stream(ctx, messages)
	if err != nil {
		log.Printf("启动流式生成失败: %v", err)
		return
	}
	defer stream.Close()

	// 逐块打印生成的文本，模拟 Chat 式 UI 中"打字机效果"的输出方式。
	for {
		chunk, err := stream.Recv()
		if err != nil {
			break
		}
		fmt.Print(chunk.Content)
	}
	fmt.Println()
}
