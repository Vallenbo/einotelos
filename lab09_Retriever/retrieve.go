package main

import (
	"context"
	"time"

	"github.com/cloudwego/eino/callbacks"
	einoRetriever "github.com/cloudwego/eino/components/retriever"
)

// RetrievePolicy 定义检索行为的可调参数，将策略与执行逻辑解耦。
// 提取为独立结构体而非分散的参数，是为了支持 A/B 测试和 query 长度自适应等高级场景。
type RetrievePolicy struct {
	TopK           int
	ScoreThreshold float64
	Index          string
	SubIndex       string
	Timeout        time.Duration
}

// RetrieveAugment：
// 1) rewrite query（让检索更稳）
// 2) 调用 Retriever.Retrieve（用公共 Options 控制 TopK/阈值/子索引/embedding 等）
// 3) 空召回兜底（防止硬塞"最像但不相关"的片段）
// 4) 组装 context（可直接进 prompt）
func RetrieveAugment(
	ctx context.Context,
	ret einoRetriever.Retriever,
	cb callbacks.Handler,
	query string,
	p RetrievePolicy,
) (*RagPack, error) {
	if p.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.Timeout)
		defer cancel()
	}

	rewrite := RewriteQuery(query)

	// 通过 Retriever Option 而非函数参数传入检索控制参数，是为了保持 Retriever 接口的通用性。
	// 这样同一个 Retriever 实例可在不同场景下使用不同的 TopK/阈值/索引。
	opts := make([]einoRetriever.Option, 0, 4)
	if p.TopK > 0 {
		opts = append(opts, einoRetriever.WithTopK(p.TopK))
	}
	if p.ScoreThreshold > 0 {
		opts = append(opts, einoRetriever.WithScoreThreshold(p.ScoreThreshold))
	}
	if p.Index != "" {
		opts = append(opts, einoRetriever.WithIndex(p.Index))
	}
	if p.SubIndex != "" {
		opts = append(opts, einoRetriever.WithSubIndex(p.SubIndex))
	}

	docs, err := ret.Retrieve(ctx, rewrite, opts...)
	if err != nil {
		return nil, err
	}

	// 空召回兜底：没有命中就不要硬拼"伪证据"
	hasKB := len(docs) > 0
	context := BuildContext(docs)
	if !hasKB {
		context = "（知识库未命中可靠内容：请基于常识回答，并提醒用户补充更多信息或更精确的问题）"
	}

	return &RagPack{
		OriginalQuery: query,
		RewriteQuery:  rewrite,
		Docs:          docs,
		Context:       context,
		HasKnowledge:  hasKB,
	}, nil
}
