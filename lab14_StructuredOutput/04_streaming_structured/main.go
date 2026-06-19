package main

// 流式结构化输出：
// 在前面三个示例中，我们都是等 LLM 生成完整回复后再解析 JSON。
// 但对于长输出，这会导致"首 token 延迟"（Time-to-First-Token）过高。
// 流式结构化输出在接收流式 token 的同时，边解析边输出结构化的增量内容。
//
// 关键挑战：LLM 的流式输出是"中间状态"——JSON 可能不完整（未闭合的花括号）。
// 需要一种"增量解析"策略：每次都尝试解析当前已收到的内容，能解析多少算多少。

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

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

	fmt.Println("===== 流式结构化输出演示 =====")
	text := `患者信息：张伟，42岁，男性。体温39.1°C，血压150/95mmHg。
主诉：发热伴咳嗽3天，咳黄痰。
诊断：社区获得性肺炎。
处方：阿莫西林克拉维酸钾 625mg tid x 7天，氨溴索 30mg tid x 7天。
建议：多饮水，注意休息，3天后复诊。`

	fmt.Printf("输入文本: %s\n\n", truncate(text, 50))
	fmt.Println("开始流式输出（每次收到新 token 时尝试解析）：")
	fmt.Println(strings.Repeat("-", 60))

	// 创建流式生成的 channel
	streamReader, err := chatModel.Stream(ctx, []*schema.Message{
		schema.SystemMessage(`从以下医疗记录中提取信息，输出 JSON 格式，包含 patient_name, age, gender, diagnosis, medications（数组）。
只输出 JSON，不要包含其他文字。
JSON 结构: {"patient_name":"...", "age": 数字, "gender":"...", "diagnosis":"...", "medications":[{"name":"...", "dosage":"..."}]}`),
		schema.UserMessage(text),
	})
	if err != nil {
		log.Fatalf("流式生成失败: %v", err)
	}

	// 流式处理：逐 token 累积并尝试增量解析
	var accumulated strings.Builder
	tokenCount := 0

	for {
		chunk, err := streamReader.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("读取流失败: %v", err)
		}

		// 累加内容
		accumulated.WriteString(chunk.Content)
		tokenCount++
		current := accumulated.String()

		// 每次收到新 token 时尝试增量解析
		parsed, progress := tryIncrementalParse(current)
		if parsed {
			fmt.Printf("\r  [Token %3d] 已解析: %s", tokenCount, truncate(progress, 50))
		} else {
			fmt.Printf("\r  [Token %3d] 累积中: %s", tokenCount, truncate(current, 50))
		}
	}

	fmt.Println("\n" + strings.Repeat("-", 60))

	// ---- 最终完整解析 ----
	finalJSON := accumulated.String()
	fmt.Printf("\n完整输出:\n%s\n", finalJSON)

	var record MedicalRecord
	if err := json.Unmarshal([]byte(extractJSON(finalJSON)), &record); err != nil {
		log.Printf("最终解析失败: %v", err)
	} else {
		fmt.Printf("\n===== 解析结果 =====\n")
		fmt.Printf("患者: %s, %d 岁, %s\n", record.PatientName, record.Age, record.Gender)
		fmt.Printf("诊断: %s\n", record.Diagnosis)
		for _, m := range record.Medications {
			fmt.Printf("  药物: %s | %s\n", m.Name, m.Dosage)
		}
	}
}
