package main

// Function Calling 结构化抽取：
// JSON Mode 依赖于 Prompt 约束，LLM 可能不严格遵守格式。
// Function Calling（工具调用）是更可靠的结构化输出方式——模型通过工具定义中的 JSON Schema
// 知道每个字段的预期类型和约束，从而生成更精确的结构化输出。
//
// 适合场景：信息抽取、实体识别、分类标注、表单填充等。

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("chatModel 初始化失败: %v", err)
	}

	// ---- 定义抽取任务的工具/函数 ----
	// 通过 ToolInfo 定义工具的名称、描述和参数 Schema。
	// 模型看到这些信息后，如果判断需要调用工具，会在回复中返回 ToolCall 请求。
	// 参数用 schema.NewParamsOneOfByParams 定义，每个参数用 *schema.ParameterInfo 描述类型和约束。
	extractTool := &schema.ToolInfo{
		Name: "extract_person_info",
		Desc: "从文本中提取人物信息，包括姓名、年龄、职业、技能和联系方式",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"name": {
				Type:     "string",
				Desc:     "人物姓名",
				Required: true,
			},
			"age": {
				Type:     "integer",
				Desc:     "人物年龄",
				Required: true,
			},
			"occupation": {
				Type:     "string",
				Desc:     "职业",
				Required: true,
			},
			"skills": {
				Type:     "array",
				Desc:     "技能列表",
				Required: true,
				SubParams: map[string]*schema.ParameterInfo{
					"items": {
						Type: "string",
					},
				},
			},
			"email": {
				Type:     "string",
				Desc:     "邮箱地址",
				Required: false,
			},
			"phone": {
				Type:     "string",
				Desc:     "电话号码",
				Required: false,
			},
		}),
	}

	// ---- 示例 1: 简单信息抽取 ----
	fmt.Println("===== 示例 1: 个人信息抽取 =====")
	text1 := `李明，28岁，是一名全栈开发工程师，精通 Go、Python 和 React。他的邮箱是 liming@example.com。`

	// 先将工具绑定到模型，再生成。
	// BindTools 让模型知道有哪些工具可用——模型返回 ToolCall 而非直接文本回答。
	if err := chatModel.BindTools([]*schema.ToolInfo{extractTool}); err != nil {
		log.Fatalf("绑定工具失败: %v", err)
	}

	result1 := extractStructured(ctx, chatModel, text1)
	fmt.Printf("原文: %s\n", truncate(text1, 50))
	printResult(result1)

	// ---- 示例 2: 自定义 Schema（商品信息）----
	fmt.Println("\n===== 示例 2: 商品信息抽取 =====")
	productTool := &schema.ToolInfo{
		Name: "extract_product",
		Desc: "从文本中提取商品信息",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"product_name": {Type: "string", Desc: "商品名称", Required: true},
			"brand":        {Type: "string", Desc: "品牌", Required: true},
			"price":        {Type: "number", Desc: "价格（元）", Required: true},
			"category":     {Type: "string", Desc: "商品类别", Required: true},
			"features": {
				Type:     "array",
				Desc:     "主要功能特点",
				Required: false,
				SubParams: map[string]*schema.ParameterInfo{
					"items": {Type: "string"},
				},
			},
		}),
	}

	if err := chatModel.BindTools([]*schema.ToolInfo{productTool}); err != nil {
		log.Fatalf("绑定工具失败: %v", err)
	}

	text2 := `小米刚发布了新款旗舰手机 Xiaomi 15 Ultra，售价 5999 元起。它配备了骁龙 8 Elite 芯片、徕卡四摄系统和 6000mAh 大电池。`
	result2 := extractStructured(ctx, chatModel, text2)
	fmt.Printf("原文: %s\n", truncate(text2, 50))
	printResult(result2)
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
