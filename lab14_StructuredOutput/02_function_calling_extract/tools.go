package main

// extractStructured 使用 Function Calling 从文本中提取结构化数据。
// 核心流程：发送文本给 LLM → LLM 决定调用工具 → 解析 ToolCall 中的参数。
// BindTools 已在 main 中完成，模型会自动选择是否调用工具。

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func extractStructured(ctx context.Context, cm *deepseek.ChatModel, text string) string {
	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage("从用户的文本中提取结构化信息，使用提供的工具输出。"),
		schema.UserMessage(text),
	})
	if err != nil {
		log.Fatalf("生成失败: %v", err)
	}

	if len(resp.ToolCalls) == 0 {
		return "{\"error\": \"模型未返回工具调用，可能是不支持 function calling 的模型\"}"
	}

	return resp.ToolCalls[0].Function.Arguments
}

func printResult(jsonStr string) {
	var data any
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		fmt.Printf("解析失败: %v\n原始: %s\n", err, jsonStr)
		return
	}
	pretty, _ := json.MarshalIndent(data, "  ", "  ")
	fmt.Printf("抽取结果:\n  %s\n", string(pretty))
}
