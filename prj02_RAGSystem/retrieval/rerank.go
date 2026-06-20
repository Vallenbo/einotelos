package retrieval

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/cloudwego/eino/schema"

	einoxrag "github.com/NuyoahCh/einotelos/einox/rag"
	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/llm"
)

type Reranker struct {
	chatModel *llm.ChatModel
}

func NewReranker(chatModel *llm.ChatModel) *Reranker {
	return &Reranker{chatModel: chatModel}
}

func (r *Reranker) Rerank(ctx context.Context, query string, docs []*einoxrag.Document, topN int) ([]*einoxrag.Document, error) {
	if len(docs) == 0 {
		return nil, nil
	}

	type scored struct {
		doc   *einoxrag.Document
		score float64
	}

	var results []scored
	for _, doc := range docs {
		score, err := r.scoreRelevance(ctx, query, doc)
		if err != nil {
			score = doc.Score
		}
		if score > 0 {
			results = append(results, scored{doc: doc, score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	limit := topN
	if limit > len(results) {
		limit = len(results)
	}

	reranked := make([]*einoxrag.Document, limit)
	for i := 0; i < limit; i++ {
		docCopy := *results[i].doc
		docCopy.Score = results[i].score
		reranked[i] = &docCopy
	}

	return reranked, nil
}

func (r *Reranker) scoreRelevance(ctx context.Context, query string, doc *einoxrag.Document) (float64, error) {
	content := doc.Content
	contentRunes := []rune(content)
	if len(contentRunes) > 1000 {
		content = string(contentRunes[:1000]) + "..."
	}

	prompt := fmt.Sprintf(`你是一个文档相关性评分助手。请判断以下文档对回答用户问题的相关程度。

用户问题：%s

文档内容：
%s

请给出 0 到 1 之间的相关度分数，0 表示完全不相关，1 表示高度相关。
只输出一个数字，不要有任何其他内容。`, query, content)

	resp, err := r.chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是一个文档相关性评分助手。只输出一个 0~1 之间的数字。"),
		schema.UserMessage(prompt),
	})
	if err != nil {
		return 0, fmt.Errorf("LLM 评分调用失败: %w", err)
	}

	scoreText := strings.TrimSpace(resp.Content)
	score, err := strconv.ParseFloat(scoreText, 64)
	if err != nil {
		return 0, fmt.Errorf("解析相关性分数失败: %w", err)
	}

	if score < 0 {
		score = 0
	}
	if score > 1 {
		score = 1
	}

	return score, nil
}
