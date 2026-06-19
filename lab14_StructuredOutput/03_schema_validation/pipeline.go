package main

// extractAndValidate 完整流程：LLM 抽取 → JSON Schema 校验 → 失败则重试修复。
// fixWithLLM 将校验错误反馈给 LLM 进行修复。
// extractJSON 从 LLM 回复中提取纯 JSON 字符串。

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func extractAndValidate(ctx context.Context, cm *deepseek.ChatModel, schemaStr, text string, maxRetries int) string {
	prompt := fmt.Sprintf(`从以下文本中提取医疗信息，严格按此 Schema 输出 JSON：
%s

请只输出合法的 JSON，不要包含其他文字。

文本: %s`, schemaStr, text)

	for attempt := 1; attempt <= maxRetries; attempt++ {
		resp, err := cm.Generate(ctx, []*schema.Message{
			schema.SystemMessage("你是一个医疗信息提取助手，严格按 JSON Schema 输出。"),
			schema.UserMessage(prompt),
		})
		if err != nil {
			log.Printf("第 %d 次尝试失败: %v", attempt, err)
			continue
		}

		jsonStr := extractJSON(resp.Content)
		errs := validateJSON(jsonStr, schemaStr)
		if len(errs) == 0 {
			return jsonStr
		}

		log.Printf("第 %d 次校验未通过: %v", attempt, errs)
		if attempt < maxRetries {
			prompt = fmt.Sprintf(`之前输出的 JSON 校验失败：
%s

错误信息：
%s

请修复后重新输出合法 JSON。记住 Schema：
%s

只输出修复后的 JSON。`, jsonStr, strings.Join(errs, "\n"), schemaStr)
		}
	}

	return `{"error": "达到最大重试次数，无法生成合法 JSON"}`
}

func fixWithLLM(ctx context.Context, cm *deepseek.ChatModel, schemaStr, badJSON string, errs []string) string {
	prompt := fmt.Sprintf(`以下 JSON 校验失败：
%s

错误：
%s

请修复后输出合法 JSON，只输出 JSON。`, badJSON, strings.Join(errs, "\n"))

	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage(fmt.Sprintf("按此 Schema 修复 JSON: %s", schemaStr)),
		schema.UserMessage(prompt),
	})
	if err != nil {
		return badJSON
	}
	return extractJSON(resp.Content)
}

func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		if idx := strings.LastIndex(s, "```"); idx != -1 {
			s = s[:idx]
		}
	}
	return strings.TrimSpace(s)
}
