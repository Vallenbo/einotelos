package retrieval

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	einoxrag "github.com/NuyoahCh/einotelos/einox/rag"
)

type SearchResult struct {
	Documents []*einoxrag.Document
	Method    string
}

type HybridRetriever struct {
	embedder    einoxrag.Embedder
	store       *einoxrag.MemoryVectorStore
	mu          sync.RWMutex
	keywordDocs map[string]*einoxrag.Document
}

func NewHybridRetriever(embedder einoxrag.Embedder, store *einoxrag.MemoryVectorStore) *HybridRetriever {
	return &HybridRetriever{
		embedder:    embedder,
		store:       store,
		keywordDocs: make(map[string]*einoxrag.Document),
	}
}

func (h *HybridRetriever) IndexKeywordDoc(doc *einoxrag.Document) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.keywordDocs[doc.ID] = doc
}

func (h *HybridRetriever) InitKeywordIndex(docs []*einoxrag.Document) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, doc := range docs {
		h.keywordDocs[doc.ID] = doc
	}
}

func (h *HybridRetriever) VectorSearch(ctx context.Context, query string, topK int) ([]*einoxrag.Document, error) {
	vectors, err := h.embedder.EmbedStrings(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("查询向量化失败: %w", err)
	}

	docs, err := h.store.Search(ctx, vectors[0], topK, 0.0)
	if err != nil {
		return nil, fmt.Errorf("向量检索失败: %w", err)
	}

	return docs, nil
}

func (h *HybridRetriever) KeywordSearch(ctx context.Context, query string, topK int) ([]*einoxrag.Document, error) {
	keywords := tokenize(query)
	if len(keywords) == 0 {
		return nil, nil
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	type scored struct {
		doc   *einoxrag.Document
		score float64
	}

	var results []scored
	for _, doc := range h.keywordDocs {
		docLower := strings.ToLower(doc.Content)
		var totalScore float64
		for _, kw := range keywords {
			count := float64(strings.Count(docLower, strings.ToLower(kw)))
			totalScore += count
		}

		if totalScore > 0 {
			docLen := float64(len([]rune(doc.Content)))
			if docLen > 0 {
				totalScore /= docLen
			}
			results = append(results, scored{doc: doc, score: totalScore})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	docs := make([]*einoxrag.Document, 0, topK)
	for i, r := range results {
		if i >= topK {
			break
		}
		docCopy := *r.doc
		docCopy.Score = r.score
		docs = append(docs, &docCopy)
	}

	return docs, nil
}

func (h *HybridRetriever) HybridSearch(ctx context.Context, query string, topK int) ([]*einoxrag.Document, error) {
	denseDocs, err := h.VectorSearch(ctx, query, topK*2)
	if err != nil {
		return nil, fmt.Errorf("向量检索失败: %w", err)
	}

	sparseDocs, err := h.KeywordSearch(ctx, query, topK*2)
	if err != nil {
		return nil, fmt.Errorf("关键词检索失败: %w", err)
	}

	const k = 60.0
	scores := make(map[string]float64)
	docMap := make(map[string]*einoxrag.Document)

	for rank, doc := range denseDocs {
		scores[doc.ID] += 1.0 / (k + float64(rank+1))
		docMap[doc.ID] = doc
	}

	for rank, doc := range sparseDocs {
		scores[doc.ID] += 1.0 / (k + float64(rank+1))
		docMap[doc.ID] = doc
	}

	type rrfResult struct {
		id    string
		score float64
	}
	var rrfResults []rrfResult
	for id, score := range scores {
		rrfResults = append(rrfResults, rrfResult{id: id, score: score})
	}

	sort.Slice(rrfResults, func(i, j int) bool {
		return rrfResults[i].score > rrfResults[j].score
	})

	docs := make([]*einoxrag.Document, 0, topK)
	for i, r := range rrfResults {
		if i >= topK {
			break
		}
		docCopy := *docMap[r.id]
		docCopy.Score = r.score
		docs = append(docs, &docCopy)
	}

	return docs, nil
}

func tokenize(text string) []string {
	words := strings.FieldsFunc(text, func(r rune) bool {
		return r == ' ' || r == '，' || r == '。' || r == '！' || r == '？' ||
			r == '、' || r == '；' || r == '：' || r == '（' || r == '）' ||
			r == '.' || r == ',' || r == '!' || r == '?' || r == ';' || r == ':'
	})

	var result []string
	seen := make(map[string]bool)
	for _, w := range words {
		runes := []rune(w)
		if len(runes) >= 2 && !seen[w] {
			result = append(result, w)
			seen[w] = true
		}
		if len(w) >= 3 && !seen[w] {
			result = append(result, w)
			seen[w] = true
		}
	}
	return result
}
