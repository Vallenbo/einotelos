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

// VisionQA 演示视觉问答（VQA）——用户围绕图像提出具体问题，模型基于图像内容回答。
// 区别于普通的"图像描述"，VQA 要求模型从图像中提取特定信息，考验模型的细粒度视觉理解能力。
func main() {
	ctx := context.Background()

	// 创建 ChatModel 实例：支持多模态（文本+图像）输入的模型才能处理 VQA 任务。
	// DeepSeek v4 Flash 原生支持多模态输入，只需在消息中混入图像 URL 即可。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建 ChatModel 实例失败: %v", err)
	}

	// 示例中的图像 URL 为占位符，实际运行时需替换为可访问的图片链接或 Base64 编码。
	// 选择 URL 方式而非 Base64，是因为 URL 方式在消息体积上有优势，尤其当图像较大时。
	imageURL := "https://example.com/product-image.jpg"

	// 场景 1：产品识别——验证模型能否从图像中提取产品类型、特征、材质等结构化信息。
	// 这是电商场景中最常见的 VQA 应用。
	fmt.Println("=== 场景 1: 产品识别 ===")
	productQuestions := []string{
		"这是什么产品？",
		"这个产品的主要特点是什么？",
		"产品的颜色和材质看起来如何？",
		"这个产品适合什么场景使用？",
	}
	askQuestionsAboutImage(ctx, chatModel, imageURL, productQuestions, "你是一个产品分析专家。")

	// 场景 2：场景理解——验证模型对复杂场景中多个元素的综合理解能力。
	// 需要同时识别地点、人物、天气、时间等多个维度。
	fmt.Println("\n=== 场景 2: 场景理解 ===")
	sceneURL := "https://example.com/street-scene.jpg"
	sceneQuestions := []string{
		"这是什么地方？",
		"图片中有多少人？",
		"天气情况如何？",
		"这个场景可能是在什么时间拍摄的？",
	}
	askQuestionsAboutImage(ctx, chatModel, sceneURL, sceneQuestions, "你是一个场景分析专家。")

	// 场景 3：文字识别（OCR）——验证模型从图像中提取和解读文字信息的能力。
	// 适用于文档扫描、截图分析、路牌识别等场景。
	fmt.Println("\n=== 场景 3: 图像中的文字识别 ===")
	textImageURL := "https://example.com/text-image.jpg"
	ocrQuestions := []string{
		"图片中有哪些文字？请全部列出。",
		"文字的语言是什么？",
		"文字内容的主题是什么？",
	}
	askQuestionsAboutImage(ctx, chatModel, textImageURL, ocrQuestions, "你是一个 OCR 专家，擅长识别图像中的文字。")

	// 场景 4：多图比较——验证模型能否同时处理多张图像并找出它们的异同。
	// 这是多模态模型区别于"单图模型"的关键能力。
	fmt.Println("\n=== 场景 4: 多图比较 ===")
	compareImages(ctx, chatModel)
}

// askQuestionsAboutImage 向模型发送同一图像的多个问题，复用相同的 chatModel 连接。
// 每次调用都是独立的 Generate 而非流式对话，便于并行提问不同方面以全面了解图像。
func askQuestionsAboutImage(ctx context.Context, chatModel model.ChatModel, imageURL string, questions []string, systemPrompt string) {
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

// compareImages 将两张图像放入同一消息的多模态内容中，让模型同时"看到"两者。
// 在同一轮请求中提供两张图，比"先描述 A 再描述 B 最后比较"的轮次方式更准确。
func compareImages(ctx context.Context, chatModel model.ChatModel) {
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

// useLocalImage 展示如何使用本地图像（而非远程 URL）进行视觉理解。
// 本地图像需读取二进制数据后转为 Base64 编码，并添加 data:image/...;base64, 前缀。
func useLocalImage(ctx context.Context, chatModel model.ChatModel, imagePath string) {
	// os.ReadFile 读取本地图像的原始字节数据，后续需编码为 Base64 格式。
	imageData, err := os.ReadFile(imagePath)
	if err != nil {
		log.Printf("读取图像文件失败: %v", err)
		return
	}

	// 将图像数据编码为 Base64 字符串，并构造 data URI 格式。
	// 必须添加 MIME 类型前缀（如 data:image/jpeg;base64,），否则模型无法识别编码格式。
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
