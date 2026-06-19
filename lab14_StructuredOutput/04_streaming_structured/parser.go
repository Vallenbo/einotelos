package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// tryIncrementalParse 尝试增量解析 JSON。
// 返回 (是否已解析出有效部分, 可读的描述)。
// 核心思路：不断补充闭合括号，直到 JSON 合法。
func tryIncrementalParse(partial string) (bool, string) {
	cleaned := extractJSON(partial)

	// 尝试直接解析
	if json.Valid([]byte(cleaned)) {
		var data map[string]any
		if err := json.Unmarshal([]byte(cleaned), &data); err == nil {
			return true, summarize(data)
		}
	}

	// 尝试补充括号后解析（处理流式中间状态）
	repaired := repairJSON(cleaned)
	if json.Valid([]byte(repaired)) {
		var data map[string]any
		if err := json.Unmarshal([]byte(repaired), &data); err == nil {
			return true, summarize(data)
		}
	}

	return false, ""
}

// repairJSON 补全未闭合的括号和引号，使 JSON 片段可解析。
func repairJSON(s string) string {
	s = strings.TrimSpace(s)

	openBrace := strings.Count(s, "{")
	closeBrace := strings.Count(s, "}")
	openBracket := strings.Count(s, "[")
	closeBracket := strings.Count(s, "]")

	// 补全花括号
	for openBrace > closeBrace {
		s += "}"
		closeBrace++
	}
	// 补全方括号
	for openBracket > closeBracket {
		s += "]"
		closeBracket++
	}

	return s
}

// summarize 从部分 JSON 中提取可读的进度信息。
func summarize(data map[string]any) string {
	var parts []string
	if name, ok := data["patient_name"]; ok {
		parts = append(parts, fmt.Sprintf("姓名=%v", name))
	}
	if age, ok := data["age"]; ok {
		parts = append(parts, fmt.Sprintf("年龄=%v", age))
	}
	if diag, ok := data["diagnosis"]; ok {
		parts = append(parts, fmt.Sprintf("诊断=%v", diag))
	}
	if meds, ok := data["medications"]; ok {
		if arr, ok := meds.([]any); ok {
			parts = append(parts, fmt.Sprintf("药物=%d 项", len(arr)))
		}
	}
	return strings.Join(parts, ", ")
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
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start != -1 && end != -1 && end > start {
		s = s[start : end+1]
	}
	return strings.TrimSpace(s)
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
