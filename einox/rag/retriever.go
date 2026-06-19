package rag

import (
	"context"
	"fmt"
)

// Retriever 检索器：查询 → 向量化 → 向量检索。
// 职责清晰且单一：接收查询文本，返回相关文档列表。
// 不关心文档如何索引、存储如何实现——这些由 VectorStore 和 Embedder 接口抽象。
type Retriever struct {
	store     VectorStore
	embedder  Embedder
	topK      int
	threshold float64
}

// RetrieverConfig 检索器配置，使用构造器模式传递依赖。
// 为什么不用 NewRetriever(store, embedder, topK, threshold)：
// 当参数增多时，具名结构体比位置参数更不容易搞混。
type RetrieverConfig struct {
	Store     VectorStore
	Embedder  Embedder
	TopK      int
	Threshold float64
}

func NewRetriever(cfg *RetrieverConfig) *Retriever {
	topK := cfg.TopK
	if topK <= 0 {
		topK = 5
	}

	threshold := cfg.Threshold
	if threshold <= 0 {
		threshold = 0.5
	}

	return &Retriever{
		store:     cfg.Store,
		embedder:  cfg.Embedder,
		topK:      topK,
		threshold: threshold,
	}
}

// Retrieve 执行完整检索流程：向量化查询 → 向量搜索 → 返回文档。
// 两个步骤通过接口解耦，任何实现了 Embedder 和 VectorStore 的类型都可以接入。
func (r *Retriever) Retrieve(ctx context.Context, query string) ([]*Document, error) {
	vectors, err := r.embedder.EmbedStrings(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("向量化查询失败: %w", err)
	}

	if len(vectors) == 0 || len(vectors[0]) == 0 {
		return nil, fmt.Errorf("向量化结果为空")
	}

	docs, err := r.store.Search(ctx, vectors[0], r.topK, r.threshold)
	if err != nil {
		return nil, fmt.Errorf("搜索失败: %w", err)
	}

	return docs, nil
}
