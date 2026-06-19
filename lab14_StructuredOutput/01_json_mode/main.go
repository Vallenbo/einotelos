package main

// JSON Mode：约束 LLM 输出为合法 JSON。
//
// 无结构的文本输出在集成到下游系统时很痛苦——你需要在字符串上写一堆 fragile 的正则或解析逻辑。
// JSON Mode 让 LLM 直接输出 JSON，配合 Go 的 struct 解析，实现"LLM → 类型安全数据"的端到端管道。
//
// 两种实现方式：
//   1. System Prompt 约束：在提示词中明确要求输出 JSON 格式（兼容性最好，但不是 100% 可靠）
//   2. ResponseFormat 参数：通过模型 API 的参数强制执行 JSON 输出（可靠但需模型支持）

import (
	"context"
	"encoding/json"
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

	// ---- 示例 1: System Prompt 约束法 ----
	fmt.Println("===== 方法一: System Prompt 约束 =====")
	text1 := `患者：张三，男，35岁，因头痛3天就诊。体温38.5°C，血压140/90mmHg。诊断：上呼吸道感染。处方：布洛芬200mg tid x 3天。`

	response1, err := chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(`从以下医疗记录中提取信息，以 JSON 格式输出，严格使用以下结构:
{
  "patient_name": "患者姓名",
  "age": 年龄(数字),
  "gender": "性别",
  "symptoms": ["症状列表"],
  "diagnosis": "诊断结果",
  "prescription": [
    {"name": "药名", "dosage": "剂量", "frequency": "频率", "duration": "疗程"}
  ]
}
只输出 JSON，不要包含其他文字。`),
		schema.UserMessage(text1),
	})
	if err != nil {
		log.Fatalf("生成失败: %v", err)
	}

	fmt.Printf("原始文本: %s\n", truncate(text1, 40))
	fmt.Printf("LLM 输出:\n%s\n", response1.Content)
	if isValidJSON(response1.Content) {
		fmt.Println("✓ JSON 格式有效")
	} else {
		fmt.Println("✗ JSON 格式无效")
	}

	// ---- 示例 2: 从 JSON 解析为 Go 结构体 ----
	fmt.Println("\n===== 方法二: 解析为 Go 结构体 =====")
	var record MedicalRecord
	if err := json.Unmarshal([]byte(extractJSON(response1.Content)), &record); err != nil {
		log.Printf("JSON 解析失败: %v", err)
	} else {
		fmt.Printf("患者: %s, %d 岁, %s\n", record.PatientName, record.Age, record.Gender)
		fmt.Printf("诊断: %s\n", record.Diagnosis)
		for _, p := range record.Prescription {
			fmt.Printf("  处方: %s | %s | %s | %s\n", p.Name, p.Dosage, p.Frequency, p.Duration)
		}
		fmt.Println("✓ 成功解析为类型安全的 Go 结构体")
	}

	// ---- 示例 3: 处理无效 JSON（容错）----
	fmt.Println("\n===== 容错演示: 修复无效 JSON =====")
	badJSON := `{"name": "测试", "value": "未闭合`
	fmt.Printf("损坏的 JSON: %s\n", badJSON)
	fixed := repairJSON(badJSON)
	fmt.Printf("修复后: %s\n", fixed)
	fmt.Printf("有效: %v\n", isValidJSON(fixed))
}
