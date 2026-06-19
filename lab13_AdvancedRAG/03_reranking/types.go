package main

// 文档类型定义与工具函数。

// Doc 表示知识库中的一条文档。
type Doc struct {
	ID      string
	Content string
}

// ScoredDoc 携带评分和排序信息的文档，用于两阶段检索传递。
type ScoredDoc struct {
	Doc
	Score  float64
	Reason string
	Rank   int
}

// truncate 截断字符串（按字符数），用于显示预览。
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
