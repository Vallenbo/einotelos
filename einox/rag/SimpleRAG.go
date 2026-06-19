package rag

import (
	"context"
)

// SimpleRAG 简化的 RAG 实现，封装了内部组件创建。
// 与 PipelineRAG 的区别：SimpleRAG 自动创建 MemoryVectorStore 和 RecursiveSplitter，
// 开箱即用，适合快速集成。PipelineRAG 则要求调用方自行注入所有依赖。
type SimpleRAG struct {
	store    VectorStore
	embedder Embedder
	splitter DocumentSplitter
	topK     int
}

// NewSimpleRAG 创建简化 RAG 实例。
// 内部创建 MemoryVectorStore 和 RecursiveSplitter，调用方只需提供 Embedder。
func NewSimpleRAG(embedder Embedder, topK int) *SimpleRAG {
	return &SimpleRAG{
		store:    NewMemoryVectorStore(),
		embedder: embedder,
		splitter: NewRecursiveSplitter(500, 50),
		topK:     topK,
	}
}

// AddText 将文本添加到知识库：分割 → 向量化 → 存储。
func (r *SimpleRAG) AddText(ctx context.Context, text string, metadata map[string]any) error {
	doc := &Document{
		ID:       generateID(text),
		Content:  text,
		MetaData: metadata,
	}

	docs, err := r.splitter.Split(ctx, []*Document{doc})
	if err != nil {
		return err
	}

	texts := make([]string, len(docs))
	for i, d := range docs {
		texts[i] = d.Content
	}

	vectors, err := r.embedder.EmbedStrings(ctx, texts)
	if err != nil {
		return err
	}

	for i, d := range docs {
		d.Vector = vectors[i]
	}

	return r.store.Add(ctx, docs)
}

// Query 查询知识库，返回拼接后的上下文和原始文档列表。
func (r *SimpleRAG) Query(ctx context.Context, query string) (string, []*Document, error) {
	vectors, err := r.embedder.EmbedStrings(ctx, []string{query})
	if err != nil {
		return "", nil, err
	}

	docs, err := r.store.Search(ctx, vectors[0], r.topK, 0.3)
	if err != nil {
		return "", nil, err
	}

	context := BuildContext(docs)
	return context, docs, nil
}

// GetStore 获取内部的 VectorStore。
// 用于统计知识库大小等管理操作（如 handleKnowledgeAdd 中的计数）。
func (r *SimpleRAG) GetStore() VectorStore {
	return r.store
}
