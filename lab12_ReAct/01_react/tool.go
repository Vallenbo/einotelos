package main

import (
	"context"
	"fmt"
	"strings"
)

// Tool 定义了 Agent 可调用的工具契约。
type Tool interface {
	Name() string
	Description() string
	Execute(ctx context.Context, input string) (string, error)
}

// CalculatorTool 实现 Tool 接口的计算器示例，用于多步数学运算。
type CalculatorTool struct{}

func (t *CalculatorTool) Name() string {
	return "Calculator"
}

func (t *CalculatorTool) Description() string {
	return "用于执行数学计算。输入应该是一个数学表达式，例如 '23 - 17 + 45'"
}

func (t *CalculatorTool) Execute(ctx context.Context, input string) (string, error) {
	input = strings.ReplaceAll(input, " ", "")

	return fmt.Sprintf("计算结果: %s = [计算结果]", input), nil
}

// SearchTool 模拟互联网搜索功能，实际应替换为 Google/Bing/Brave 等搜索引擎 API。
type SearchTool struct{}

func (t *SearchTool) Name() string {
	return "Search"
}

func (t *SearchTool) Description() string {
	return "用于搜索互联网信息。输入应该是搜索查询"
}

func (t *SearchTool) Execute(ctx context.Context, input string) (string, error) {
	return fmt.Sprintf("搜索 '%s' 的结果: [这里是搜索结果的摘要]", input), nil
}

// KnowledgeTool 模拟内部知识库查询，实际应接入向量数据库或知识图谱。
type KnowledgeTool struct{}

func (t *KnowledgeTool) Name() string {
	return "Knowledge"
}

func (t *KnowledgeTool) Description() string {
	return "用于查询内部知识库。输入应该是要查询的主题或问题"
}

func (t *KnowledgeTool) Execute(ctx context.Context, input string) (string, error) {
	knowledgeBase := map[string]string{
		"Python": "Python 是由 Guido van Rossum 在 1991 年创建的编程语言。",
		"北京":     "北京是中国的首都，有许多著名景点如故宫、长城、天安门等。",
	}

	for key, value := range knowledgeBase {
		if strings.Contains(input, key) {
			return value, nil
		}
	}

	return "知识库中未找到相关信息", nil
}
