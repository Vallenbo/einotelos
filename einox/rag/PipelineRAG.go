package rag

import (
	"context"
	"fmt"
)

// PipelineRAG 完整的 RAG 流水线：索引 + 检索。
// 相比 SimpleRAG，PipelineRAG 把索引（IndexDocuments）和检索（Query）分开，
// 适合需要精细控制索引过程的场景。
type PipelineRAG struct {
	retriever *Retriever
	splitter  DocumentSplitter
}

func NewPipelineRAG(retriever *Retriever, splitter DocumentSplitter) *PipelineRAG {
	return &PipelineRAG{
		retriever: retriever,
		splitter:  splitter,
	}
}

// IndexDocuments 将文档加入知识库：分割 → 向量化 → 存储。
// 三个步骤串行执行，任一失败则整体回滚（调用方负责事务）。
func (p *PipelineRAG) IndexDocuments(ctx context.Context, docs []*Document) error {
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
func (p *PipelineRAG) Query(ctx context.Context, query string) (*RAGResult, error) {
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
