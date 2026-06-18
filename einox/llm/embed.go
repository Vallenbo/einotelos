package llm

import (
	"context"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino/components/embedding"

	"github.com/NuyoahCh/einotelos/einox/config"
)

// Embedder 基于火山引擎 ARK 的向量化模型封装。
// 将文本转为浮点数向量，用于 RAG 流程中的文档和查询向量化。
// 实现了 rag.Embedder 接口（通过 Go 的隐式接口实现，无需显式声明）。
type Embedder struct {
	inner embedding.Embedder
}

// NewEmbedder 创建 ARK Embedder 实例。
// 使用与 ChatModel 相同的 ARKConfig，但模型名使用 cfg.EmbeddingModel（通常不同）。
func NewEmbedder(ctx context.Context, cfg *config.ARKConfig) (*Embedder, error) {
	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey: cfg.APIKey,
		Model:  cfg.EmbeddingModel,
	})
	if err != nil {
		return nil, err
	}
	return &Embedder{inner: embedder}, nil
}

// EmbedStrings 将多个文本转为向量。
func (e *Embedder) EmbedStrings(ctx context.Context, texts []string) ([][]float64, error) {
	return e.inner.EmbedStrings(ctx, texts)
}
