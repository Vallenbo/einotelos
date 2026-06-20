package rag

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/schema"

	einoxrag "github.com/NuyoahCh/einotelos/einox/rag"
	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/citation"
	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/llm"
	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/retrieval"
)

type ConversationalRAG struct {
	chatModel *llm.ChatModel
	embedder  einoxrag.Embedder
	retriever *retrieval.HybridRetriever
	reranker  *retrieval.Reranker
	rewriter  *retrieval.QueryRewriter
	formatter *citation.CitationFormatter
}

func NewConversationalRAG(chatModel *llm.ChatModel, embedder einoxrag.Embedder, store *einoxrag.MemoryVectorStore) *ConversationalRAG {
	return &ConversationalRAG{
		chatModel: chatModel,
		embedder:  embedder,
		retriever: retrieval.NewHybridRetriever(embedder, store),
		reranker:  retrieval.NewReranker(chatModel),
		rewriter:  retrieval.NewQueryRewriter(chatModel),
		formatter: &citation.CitationFormatter{},
	}
}

func (c *ConversationalRAG) Query(ctx context.Context, query string, history []*schema.Message) (*RAGResponse, error) {
	rewrittenQuery, err := c.rewriter.Rewrite(ctx, query)
	if err != nil {
		rewrittenQuery = query
	}

	docs, err := c.retriever.HybridSearch(ctx, rewrittenQuery, 6)
	if err != nil {
		return nil, fmt.Errorf("混合检索失败: %w", err)
	}

	var topDocs []*einoxrag.Document
	if len(docs) > 0 {
		topDocs, err = c.reranker.Rerank(ctx, query, docs, 3)
		if err != nil {
			if len(docs) > 3 {
				topDocs = docs[:3]
			} else {
				topDocs = docs
			}
		}
	}

	contextText := einoxrag.BuildContext(topDocs)

	systemPrompt := `你是一个基于知识库的智能问答助手。请根据以下参考资料回答用户的问题。

回答规则：
1. 优先使用参考资料中的信息，如果资料不足以回答问题，请明确说明。
2. 回答要准确、简洁，引用资料时用自己的话组织，不要直接复制。
3. 如果资料中有多种说法，请综合考虑后给出最合理的回答。
4. 相关资料时效性不确定时，请说明。
5. 使用中文回答。

参考资料：
` + contextText

	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
	}

	for _, h := range history {
		messages = append(messages, h)
	}

	messages = append(messages, schema.UserMessage(query))

	resp, err := c.chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("LLM 生成回答失败: %w", err)
	}

	answer := resp.Content
	if len(topDocs) > 0 {
		answer = c.formatter.FormatWithCitations(answer, topDocs)
	}

	return &RAGResponse{
		Answer:       answer,
		Sources:      topDocs,
		RewriteQuery: rewrittenQuery,
	}, nil
}
