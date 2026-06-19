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

	imageURL := "https://example.com/product-image.jpg"

	fmt.Println("=== 场景 1: 产品识别 ===")
	productQuestions := []string{
		"这是什么产品？",
		"这个产品的主要特点是什么？",
		"产品的颜色和材质看起来如何？",
		"这个产品适合什么场景使用？",
	}
	askQuestionsAboutImage(ctx, chatModel, imageURL, productQuestions, "你是一个产品分析专家。")

	fmt.Println("\n=== 场景 2: 场景理解 ===")
	sceneURL := "https://example.com/street-scene.jpg"
	sceneQuestions := []string{
		"这是什么地方？",
		"图片中有多少人？",
		"天气情况如何？",
		"这个场景可能是在什么时间拍摄的？",
	}
	askQuestionsAboutImage(ctx, chatModel, sceneURL, sceneQuestions, "你是一个场景分析专家。")

	fmt.Println("\n=== 场景 3: 图像中的文字识别 ===")
	textImageURL := "https://example.com/text-image.jpg"
	ocrQuestions := []string{
		"图片中有哪些文字？请全部列出。",
		"文字的语言是什么？",
		"文字内容的主题是什么？",
	}
	askQuestionsAboutImage(ctx, chatModel, textImageURL, ocrQuestions, "你是一个 OCR 专家，擅长识别图像中的文字。")

	fmt.Println("\n=== 场景 4: 多图比较 ===")
	compareImages(ctx, chatModel)
}
