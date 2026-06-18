package rag

import (
	"context"
	"math"
	"sort"
	"sync"
)

// VectorStore 向量存储接口。
// 将文档的向量表示存入内存（或外部数据库），并支持基于余弦相似度的检索。
// 定义为接口便于切换不同的后端实现（内存、Milvus、FAISS 等）。
type VectorStore interface {
	Add(ctx context.Context, docs []*Document) error
	Search(ctx context.Context, query []float64, topK int, threshold float64) ([]*Document, error)
	Delete(ctx context.Context, ids []string) error
	Clear(ctx context.Context) error
}

// MemoryVectorStore 基于内存的向量存储实现。
// 使用 sync.RWMutex 保证并发安全，适用于单机开发和小规模知识库场景。
// 生产环境应替换为专业的向量数据库。
type MemoryVectorStore struct {
	mu        sync.RWMutex
	documents map[string]*Document
}

func NewMemoryVectorStore() *MemoryVectorStore {
	return &MemoryVectorStore{
		documents: make(map[string]*Document),
	}
}

func (s *MemoryVectorStore) Add(ctx context.Context, docs []*Document) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, doc := range docs {
		s.documents[doc.ID] = doc
	}
	return nil
}

func (s *MemoryVectorStore) Search(ctx context.Context, query []float64, topK int, threshold float64) ([]*Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	type scored struct {
		doc   *Document
		score float64
	}
	var results []scored

	for _, doc := range s.documents {
		if len(doc.Vector) == 0 {
			continue
		}
		score := cosineSimilarity(query, doc.Vector)
		if score >= threshold {
			results = append(results, scored{doc: doc, score: score})
		}
	}

	// 按相似度降序排列，取 topK
	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})
	if len(results) > topK {
		results = results[:topK]
	}

	docs := make([]*Document, len(results))
	for i, r := range results {
		doc := *r.doc
		doc.Score = r.score
		docs[i] = &doc
	}
	return docs, nil
}

func (s *MemoryVectorStore) Delete(ctx context.Context, ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, id := range ids {
		delete(s.documents, id)
	}
	return nil
}

func (s *MemoryVectorStore) Clear(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.documents = make(map[string]*Document)
	return nil
}

func (s *MemoryVectorStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.documents)
}

// cosineSimilarity 计算两个向量的余弦相似度。
// 结果在 [-1, 1] 范围，越接近 1 表示方向越一致。
// 注意：这里假设两个向量长度相等且非零，调用方需要保证这一点。
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
