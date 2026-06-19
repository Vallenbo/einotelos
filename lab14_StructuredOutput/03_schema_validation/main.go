package main

// Schema 校验与自动修复：
// LLM 输出的 JSON 即使格式正确，字段值也可能不符合预期——例如 age 字段应为整数却输出了字符串。
// 本示例演示如何用 JSON Schema 校验 LLM 输出，并在校验不通过时自动触发修复。
//
// 核心流程：LLM 输出 → JSON 校验 → 校验失败 → 将错误反馈给 LLM 修复 → 重试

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
		log.Fatalf("chatModel 初始化失败: %v", err)
	}

	schemaDef := `{
		"type": "object",
		"properties": {
			"patient_name":  {"type": "string", "minLength": 1},
			"age":           {"type": "integer", "minimum": 0, "maximum": 150},
			"temperature":   {"type": "number"},
			"diagnosis":     {"type": "string", "minLength": 1},
			"medications": {
				"type": "array",
				"items": {
					"type": "object",
					"properties": {
						"name":   {"type": "string"},
						"dosage": {"type": "string"},
						"days":   {"type": "integer", "minimum": 1}
					},
					"required": ["name", "dosage"]
				}
			}
		},
		"required": ["patient_name", "age", "diagnosis"]
	}`

	// ---- 示例 1: 端到端抽取 → 校验 → 修复 ----
	fmt.Println("===== 完整流程: 医疗信息抽取 + 校验 + 自动修复 =====")
	text := "患者王五，45岁，体温38.2度，诊断为急性扁桃体炎，开具阿莫西林胶囊 0.5g tid x 5天。"
	result := extractAndValidate(ctx, chatModel, schemaDef, text, 3)
	fmt.Printf("最终结果:\n%s\n", result)

	// ---- 示例 2: 修复有问题的 JSON ----
	fmt.Println("\n===== 修复演示: 无效 JSON 自动修复 =====")
	badJSON := `{"patient_name": "赵六", "age": -5, "temperature": "三十八度二", "diagnosis": "感冒"}`
	fmt.Printf("有问题的输出: %s\n", badJSON)
	verrs := validateJSON(badJSON, schemaDef)
	fmt.Printf("校验错误: %v\n", verrs)
	fixed := fixWithLLM(ctx, chatModel, schemaDef, badJSON, verrs)
	fmt.Printf("修复后: %s\n", fixed)

	// ---- 示例 3: 容错 ----
	fmt.Println("\n===== 容错演示: 重试耗尽 =====")
	impossible := `{"patient_name": "测试", "age": 999, "diagnosis": ""}`
	result3 := extractAndValidate(ctx, chatModel, schemaDef, impossible, 2)
	fmt.Printf("结果: %s\n", result3)
}
