package main

import (
	"context"
	"sort"
	"strings"
)

// denseRetrieve 模拟向量检索：计算 query 与每篇文档的语义相似度。
// 真实项目中由向量数据库完成，此处用关键词重叠率模拟以便独立运行。
func denseRetrieve(ctx context.Context, query string, docs []Doc) []ScoredDoc {
	query = strings.ToLower(query)
	var results []ScoredDoc

	for _, doc := range docs {
		score := simulateSemanticScore(query, strings.ToLower(doc.Content))
		results = append(results, ScoredDoc{Doc: doc, Score: score})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
	for i := range results {
		results[i].Rank = i + 1
	}
	return results
}

// simulateSemanticScore 模拟语义相似度计算，用于脱离向量数据库的演示环境。
func simulateSemanticScore(query, content string) float64 {
	queryWords := strings.Fields(query)
	contentWords := strings.Fields(content)
	score := 0.0

	synonyms := map[string][]string{
		"狗":  {"犬", "狗狗", "小狗"},
		"新手": {"初学者", "入门", "初次"},
		"品种": {"种类", "类型", "犬种"},
		"适合": {"适宜", "合适", "推荐"},
		"饲养": {"养", "喂养", "照顾"},
	}

	querySet := make(map[string]bool)
	for _, w := range queryWords {
		querySet[w] = true
		if syns, ok := synonyms[w]; ok {
			for _, s := range syns {
				querySet[s] = true
			}
		}
	}

	for _, cw := range contentWords {
		if querySet[cw] {
			score += 1.0
		}
		for qw := range querySet {
			if syns, ok := synonyms[qw]; ok {
				for _, s := range syns {
					if s == cw {
						score += 0.8
					}
				}
			}
		}
	}

	return score / float64(len(contentWords)+1)
}
