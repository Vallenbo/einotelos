package main

import (
	"log"

	"context"
	rr "github.com/cloudwego/eino-ext/components/retriever/redis"
)

// retrieveMulti 向多个 query 分别发起检索，按分数去重合并结果。
// 去重策略：相同内容的文档只保留最高分的一次匹配。
func retrieveMulti(ctx context.Context, ret *rr.Retriever, queries []string, topK int) ([]string, error) {
	seen := make(map[string]float64)
	var docs []string

	for _, q := range queries {
		results, err := ret.Retrieve(ctx, q)
		if err != nil {
			log.Printf("query %q 检索失败: %v", q, err)
			continue
		}
		for _, d := range results {
			key := d.Content
			if len(key) > 50 {
				key = key[:50]
			}
			if float64Ptr(d.Score) > seen[key] {
				seen[key] = float64Ptr(d.Score)
			}
		}
	}

	for content := range seen {
		docs = append(docs, content)
	}
	return docs, nil
}
