package main

import "strings"

// KnowledgeTool 知识库工具：每个工具对应一个独立的知识领域。
type KnowledgeTool struct {
	Name        string
	Description string
	Knowledge   map[string]string
}

// Query 在知识库中检索相关内容。
// 此处用简单的关键词匹配模拟语义检索，真实项目接入向量数据库。
func (t *KnowledgeTool) Query(input string) string {
	input = strings.ToLower(input)
	var results []string

	for key, value := range t.Knowledge {
		if strings.Contains(input, strings.ToLower(key)) {
			results = append(results, value)
		}
		// 同义词匹配
		if strings.Contains(input, "狗") && strings.Contains(key, "犬") {
			results = append(results, value)
		}
	}

	if len(results) == 0 {
		return "知识库中未找到直接相关的信息。"
	}
	return strings.Join(results, "\n")
}
