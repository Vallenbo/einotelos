package main

import "strings"

// simulatedRetrieve 模拟向量检索，在混入噪音的文档中召回候选。
// 真实项目中替换为向量数据库的 Retrieve 调用。
func simulatedRetrieve(query string, docs []string) []string {
	query = strings.ToLower(query)
	queryTerms := strings.Fields(query)
	scored := make(map[string]float64)

	for _, doc := range docs {
		lower := strings.ToLower(doc)
		score := 0.0
		for _, t := range queryTerms {
			if strings.Contains(lower, t) {
				score += 1.0
			}
		}
		if score > 0 {
			scored[doc] = score
		}
	}

	var results []string
	for doc := range scored {
		results = append(results, doc)
	}
	return results
}
