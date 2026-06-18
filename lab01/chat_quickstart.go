package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func main() {
	// 入口函数，展示最简单的 ChatModel 调用流程。目标是让读者在 1 分钟内跑通"发消息 -> 收回复"的完整链路。

	// 创建空上下文作为所有调用的根。Go 标准库约定 context.Background() 是 context 树的根节点。
	ctx := context.Background()

	// 创建 DeepSeek ChatModel 实例。通过环境变量读 API Key，避免硬编码密钥导致泄露风险。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		// 注释掉火山 ARK 的代码，改用通用 DeepSeek 兼容接口以便读者自由切换服务商
		// APIKey: os.Getenv("ARK_API_KEY"),
		// Model:  os.Getenv("ARK_MODEL_NAME"),
		// 注：也可以使用 .env 文件统一管理环境变量
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),      // 从环境变量读取，与 .env 效果等价，但更简单直接
		Model:   "deepseek-v4-flash",                // 明确指定模型名，避免依赖服务端默认值导致行为不一致
		BaseURL: "https://ai-chat.uimpcloud.com/v1", // 自定义 API 地址，方便接入第三方兼容接口或无网环境
	})
	if err != nil {
		log.Fatalf("创建 ChatModel 实例失败: %v", err)
	}

	// 构造消息列表：System 消息设定角色和对话约束，User 消息是实际提问。
	// 两段式结构是 ChatModel 的标准用法：先定义"你是谁"，再提"你要做什么"。
	messages := []*schema.Message{
		schema.SystemMessage("你是一个知识渊博的篮球解说员"),            // System 消息告诉模型扮演什么角色，限定回复立场和知识范围
		schema.UserMessage("你好，请介绍一下 Kobe Bryant 的职业生涯。"), // User 消息是用户的实际输入，模型以此为基础生成回答
	}

	// 调用 Generate 执行一次完整的 LLM 推理。Generate 是非流式接口，等待完整回复后才返回。
	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Fatalf("生成响应失败: %v", err)
	}

	// 打印模型回复的文本内容。Content 字段是模型生成的主要输出。
	fmt.Printf("AI 响应: %s\n", response.Content)

	// 可选地输出 Token 用量统计，帮助开发者理解每次调用的成本。
	// ResponseMeta 在某些模型/服务商（如 DeepSeek）返回，非标字段需判空。
	if response.ResponseMeta != nil && response.ResponseMeta.Usage != nil {
		fmt.Printf("\nToken 使用统计:\n")
		fmt.Printf("  输入 Token: %d\n", response.ResponseMeta.Usage.PromptTokens)
		fmt.Printf("  输出 Token: %d\n", response.ResponseMeta.Usage.CompletionTokens)
		fmt.Printf("  总计 Token: %d\n", response.ResponseMeta.Usage.TotalTokens)
	}
}
