package main

import "fmt"

// Doc 表示知识库中的一篇文档。
type Doc struct {
	ID       string
	Content  string
	Category string
}

// ScoredDoc 携带检索分数的文档，用于排序和融合。
type ScoredDoc struct {
	Doc
	Score float64
	Rank  int
}

func printResults(label string, results []ScoredDoc) {
	fmt.Printf("--- %s ---\n", label)
	for i, d := range results {
		fmt.Printf("  [%d] %s (score=%.4f)\n    %s\n", i+1, d.ID[:4], d.Score, truncate(d.Content, 40))
	}
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
