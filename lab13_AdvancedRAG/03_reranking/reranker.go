package main

// 精排阶段：使用 LLM 对粗召结果逐篇评估相关性并重新排序。
//
// LLM 重排序的优势：理解语义和上下文，能判断"泰迪"是否与"新手养狗"相关。
// 劣势：速度慢、成本高——适合对 Top-K 结果精排，不适合全量排序。

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// llmRerank 使用 LLM 对粗召结果逐篇评估相关性并重新排序。
func llmRerank(ctx context.Context, cm model.ToolCallingChatModel, query string, docs []ScoredDoc, topK int) ([]ScoredDoc, error) {
	type ranked struct {
		index  int
		score  int
		reason string
	}

	var rankings []ranked

	for i, doc := range docs {
		prompt := fmt.Sprintf(`请判断以下文档是否与用户问题相关。
只输出一个分数（0-10）和简短原因，格式: '分数: X | 原因: ...'

用户问题: %s
文档内容: %s`, query, doc.Content)

		resp, err := cm.Generate(ctx, []*schema.Message{
			schema.SystemMessage("你是一个文档相关性评估助手。严格按格式输出。"),
			schema.UserMessage(prompt),
		})
		if err != nil {
			log.Printf("文档 %s 评估失败: %v", doc.ID, err)
			continue
		}

		score := parseScore(resp.Content)
		reason := parseReason(resp.Content)
		rankings = append(rankings, ranked{index: i, score: score, reason: reason})
	}

	sort.Slice(rankings, func(i, j int) bool {
		return rankings[i].score > rankings[j].score
	})

	var results []ScoredDoc
	for i, r := range rankings {
		if i >= topK {
			break
		}
		d := docs[r.index]
		d.Score = float64(r.score)
		d.Reason = r.reason
		results = append(results, d)
	}
	return results, nil
}

func parseScore(s string) int {
	for i := 0; i <= 10; i++ {
		if strings.Contains(s, fmt.Sprintf("分数: %d", i)) || strings.Contains(s, fmt.Sprintf("Score: %d", i)) {
			return i
		}
	}
	return 5
}

func parseReason(s string) string {
	if idx := strings.Index(s, "|"); idx != -1 {
		part := strings.TrimSpace(s[idx+1:])
		part = strings.TrimPrefix(part, "原因: ")
		part = strings.TrimPrefix(part, "Reason: ")
		return part
	}
	return truncate(s, 40)
}
