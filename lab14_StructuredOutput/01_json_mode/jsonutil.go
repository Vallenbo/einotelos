package main

import (
	"encoding/json"
	"strings"
)

// isValidJSON 简单校验字符串是否为合法 JSON。
func isValidJSON(s string) bool {
	s = extractJSON(s)
	return json.Valid([]byte(s))
}

// extractJSON 从 LLM 回复中提取 JSON 部分（去除 markdown 代码块标记等噪音）。
// LLM 有时会在 JSON 外套上 ```json ... ``` 标记，需要剥离。
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		if idx := strings.LastIndex(s, "```"); idx != -1 {
			s = s[:idx]
		}
	}
	// 找到第一个 { 和最后一个 }
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start != -1 && end != -1 && end > start {
		s = s[start : end+1]
	}
	return strings.TrimSpace(s)
}

// repairJSON 简单修复常见 JSON 格式问题：补全未闭合的花括号、方括号。
func repairJSON(s string) string {
	s = strings.TrimSpace(s)
	openBrace := strings.Count(s, "{")
	closeBrace := strings.Count(s, "}")
	openBracket := strings.Count(s, "[")
	closeBracket := strings.Count(s, "]")

	for openBrace > closeBrace {
		s += "}"
		closeBrace++
	}
	for openBracket > closeBracket {
		s += "]"
		closeBracket++
	}
	return s
}
