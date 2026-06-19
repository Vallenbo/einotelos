package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 三个示例展示不同场景下的参数配置策略：
	// - 基础示例：默认参数，最简配置
	// - 高级示例：精确控制输出格式和随机性
	// - 创意示例：高随机性，适合文学创作
	fmt.Println("=== 示例1: 基础配置 ===")
	basicExample(ctx)

	fmt.Println("\\n=== 示例2: 高级配置 ===")
	advancedExample(ctx)

	fmt.Println("\\n=== 示例3: 创意写作配置 ===")
	creativeExample(ctx)
}

// basicExample 基础配置示例。只设置必要的连接参数，其他用模型默认值，
// 适合不需要精细控制输出行为的场景。
func basicExample(ctx context.Context) {
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建失败: %v", err)
	}

	messages := []*schema.Message{
		schema.SystemMessage("你是一个友好的 AI 助手"),
		schema.UserMessage("用一句话介绍 Eino 框架"),
	}

	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Fatalf("生成失败: %v", err)
	}

	fmt.Printf("AI 响应: %s\\n", response.Content)
	printTokenUsage(response)
}

// advancedExample 高级配置示例。通过设置 Temperature、TopP、MaxTokens 等参数精确控制输出行为，
// 适用于需要确定性回复的场景，如技术文档撰写。
func advancedExample(ctx context.Context) {
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
		Timeout: 30 * time.Second,

		// Temperature 控制输出随机性。0.7 是平衡值：既保留一定创造性，又不至于偏离主题太远。
		Temperature: 0.7,
		// TopP 核采样：0.9 意味着在累积概率达 90% 的候选词中采样，0.7+0.9 组合适合技术文档。
		TopP: 0.9,
		// MaxTokens 限制输出长度，防止模型无限制生成（按 token 计费，节约成本）。
		MaxTokens: 500,

		// Stop 序列：遇到双换行或"总结:"时立即停止生成，确保输出格式可控。
		Stop: []string{"\n\n", "总结:"},

		// PresencePenalty 抑制重复话题，FrequencyPenalty 抑制重复词语，
		// 正值组合使技术文档更简洁、不啰嗦。
		PresencePenalty:  0.6,
		FrequencyPenalty: 0.5,
	})
	if err != nil {
		log.Fatalf("创建失败: %v", err)
	}

	messages := []*schema.Message{
		schema.SystemMessage("你是一个专业的技术文档撰写专家"),
		schema.UserMessage("详细介绍 Eino 框架的核心特性，包括架构、组件和优势"),
	}

	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Fatalf("生成失败: %v", err)
	}

	fmt.Printf("AI 响应: %s\\n", response.Content)
	printTokenUsage(response)
}

// creativeExample 创意写作配置示例。使用高 Temperature 和低惩罚系数，
// 让模型产生更多样性和创造性的输出，适合故事生成、创意文案等场景。
func creativeExample(ctx context.Context) {
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",

		// Temperature 1.2（较高），让模型产生出人意料的词语组合，适合创意写作。
		Temperature: 1.2,
		// TopP 0.95 几乎保留所有可能性，与高 Temperature 配合产生多样性输出。
		TopP: 0.95,
		// MaxTokens 800 给予更长的生成空间，故事场景通常需要较完整的情节展开。
		MaxTokens: 800,

		// 降低惩罚系数，允许一定程度的重复用语，这在叙事文体中是自然的。
		PresencePenalty:  0.3,
		FrequencyPenalty: 0.3,
	})
	if err != nil {
		log.Fatalf("创建失败: %v", err)
	}

	messages := []*schema.Message{
		schema.SystemMessage("你是一个富有创造力的故事作家"),
		schema.UserMessage("创作一个关于 AI 框架变成超级英雄的有趣故事开头"),
	}

	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Fatalf("生成失败: %v", err)
	}

	fmt.Printf("AI 响应: %s\\n", response.Content)
	printTokenUsage(response)
}

// printTokenUsage 打印 Token 使用统计。ResponseMeta 和 Usage 是可选字段（部分模型不返回），
// 在调用方做 nil 检查避免 panic。打印 Token 用量有助于监控成本和分析 prompt 长短。
func printTokenUsage(response *schema.Message) {
	if response.ResponseMeta != nil && response.ResponseMeta.Usage != nil {
		fmt.Printf("\\nToken 使用统计:\\n")
		fmt.Printf("  输入 Token: %d\\n", response.ResponseMeta.Usage.PromptTokens)
		fmt.Printf("  输出 Token: %d\\n", response.ResponseMeta.Usage.CompletionTokens)
		fmt.Printf("  总计 Token: %d\\n", response.ResponseMeta.Usage.TotalTokens)
		if response.ResponseMeta.Usage.PromptTokenDetails.CachedTokens > 0 {
			fmt.Printf("  缓存 Token: %d\\n", response.ResponseMeta.Usage.PromptTokenDetails.CachedTokens)
		}
	}
}
