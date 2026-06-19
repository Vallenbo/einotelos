package main

// 粗召阶段：模拟向量检索，快速召回大量候选文档。

import (
	"sort"
	"strings"
)

// coarseRetrieve 模拟向量检索粗召，返回大量候选。
func coarseRetrieve(query string, docs []Doc, topK int) []ScoredDoc {
	query = strings.ToLower(query)
	queryWords := strings.Fields(query)
	querySet := make(map[string]bool)
	for _, w := range queryWords {
		querySet[w] = true
	}

	var results []ScoredDoc
	for _, doc := range docs {
		content := strings.ToLower(doc.Content)
		score := 0.0
		for _, cw := range strings.Fields(content) {
			if querySet[cw] {
				score += 1.0
			}
		}
		score /= float64(len(strings.Fields(content)) + 1)
		results = append(results, ScoredDoc{Doc: doc, Score: score})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
	if len(results) > topK {
		results = results[:topK]
	}
	return results
}
