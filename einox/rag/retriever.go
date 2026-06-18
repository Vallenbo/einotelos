package rag

import (
	"context"
	"fmt"
	"strings"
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

// RAGPipeline 完整的 RAG 流水线：索引 + 检索。
// 相比 SimpleRAG，RAGPipeline 把索引（IndexDocuments）和检索（Query）分开，
// 适合需要精细控制索引过程的场景。
type RAGPipeline struct {
	retriever *Retriever
	splitter  DocumentSplitter
}

func NewRAGPipeline(retriever *Retriever, splitter DocumentSplitter) *RAGPipeline {
	return &RAGPipeline{
		retriever: retriever,
		splitter:  splitter,
	}
}

// IndexDocuments 将文档加入知识库：分割 → 向量化 → 存储。
// 三个步骤串行执行，任一失败则整体回滚（调用方负责事务）。
func (p *RAGPipeline) IndexDocuments(ctx context.Context, docs []*Document) error {
	if p.splitter != nil {
		var err error
		docs, err = p.splitter.Split(ctx, docs)
		if err != nil {
			return fmt.Errorf("分割文档失败: %w", err)
		}
	}

	texts := make([]string, len(docs))
	for i, doc := range docs {
		texts[i] = doc.Content
	}

	vectors, err := p.retriever.embedder.EmbedStrings(ctx, texts)
	if err != nil {
		return fmt.Errorf("向量化失败: %w", err)
	}

	for i, doc := range docs {
		doc.Vector = vectors[i]
	}

	if err := p.retriever.store.Add(ctx, docs); err != nil {
		return fmt.Errorf("存储失败: %w", err)
	}

	return nil
}

// Query 检索并构建 LLM-friendly 的上下文。
func (p *RAGPipeline) Query(ctx context.Context, query string) (*RAGResult, error) {
	docs, err := p.retriever.Retrieve(ctx, query)
	if err != nil {
		return nil, err
	}

	context := BuildContext(docs)

	return &RAGResult{
		Query:        query,
		Documents:    docs,
		Context:      context,
		HasKnowledge: len(docs) > 0,
	}, nil
}

// RAGResult RAG 查询结果，包含检索到的文档和拼接好的上下文文本。
type RAGResult struct {
	Query        string
	Documents    []*Document
	Context      string
	HasKnowledge bool
}

// BuildContext 将检索到的文档拼接成 LLM 友好的上下文文本。
// 格式：每条文档标注序号和相似度分数，方便 LLM 判断信息可信度。
func BuildContext(docs []*Document) string {
	if len(docs) == 0 {
		return "（知识库未命中相关内容）"
	}

	var builder strings.Builder
	for i, doc := range docs {
		builder.WriteString(fmt.Sprintf("【参考资料 %d】(相关度: %.2f)\n", i+1, doc.Score))
		builder.WriteString(doc.Content)
		builder.WriteString("\n\n")
	}

	return builder.String()
}

// SimpleRAG 简化的 RAG 实现，封装了内部组件创建。
// 与 RAGPipeline 的区别：SimpleRAG 自动创建 MemoryVectorStore 和 RecursiveSplitter，
// 开箱即用，适合快速集成。RAGPipeline 则要求调用方自行注入所有依赖。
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
