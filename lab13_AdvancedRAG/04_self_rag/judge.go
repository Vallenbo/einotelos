package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// filterRelevant 对每篇候选文档做相关性判断。
// 这不是简单的关键词匹配——LLM 能理解"泰迪"属于"狗"、"适合新手"等语义关系。
// 实际项目中可用 Cross-encoder（如 BGE-Reranker）替代 LLM，速度更快。
func filterRelevant(ctx context.Context, cm model.ToolCallingChatModel, query string, candidates []string) ([]string, error) {
	var relevant []string

	for _, doc := range candidates {
		prompt := fmt.Sprintf(`判断以下文档是否与用户问题相关。
只输出 "相关" 或 "不相关"。

用户问题: %s
文档内容: %s`, query, doc)

		resp, err := cm.Generate(ctx, []*schema.Message{
			schema.SystemMessage("你是一个文档相关性判断助手。仅输出「相关」或「不相关」。"),
			schema.UserMessage(prompt),
		})
		if err != nil {
			log.Printf("判断文档失败: %v", err)
			continue
		}

		answer := strings.TrimSpace(resp.Content)
		isRelevant := strings.Contains(answer, "相关") && !strings.Contains(answer, "不相关")
		fmt.Printf("  %s → %s\n", truncate(doc, 30), answer)
		if isRelevant {
			relevant = append(relevant, doc)
		}
	}

	return relevant, nil
}
