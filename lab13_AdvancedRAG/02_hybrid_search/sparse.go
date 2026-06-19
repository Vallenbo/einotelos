package main

import (
	"math"
	"sort"
	"strings"
)

// bm25Retrieve 模拟 BM25 检索。
// 真实 BM25 包含词频(TF)、逆文档频率(IDF)和文档长度归一化，此处用简化版演示核心逻辑。
func bm25Retrieve(query string, docs []Doc) []ScoredDoc {
	query = strings.ToLower(query)
	queryTerms := strings.Fields(query)
	totalDocs := len(docs)

	var results []ScoredDoc

	for _, doc := range docs {
		content := strings.ToLower(doc.Content)
		score := 0.0

		for _, term := range queryTerms {
			df := 0
			for _, d := range docs {
				if strings.Contains(strings.ToLower(d.Content), term) {
					df++
				}
			}
			idf := math.Log(1 + (float64(totalDocs)-float64(df)+0.5)/(float64(df)+0.5))
			if df == 0 {
				idf = 0
			}

			tf := float64(strings.Count(content, term))
			k1 := 1.2
			score += idf * (tf * (k1 + 1)) / (tf + k1)
		}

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
